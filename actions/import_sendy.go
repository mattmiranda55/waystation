package actions

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

const TemplatesType = "Templates"

var sendyStages = []string{"lists", "subscribers", "templates"}

type SendyDatabase struct {
	Host     string
	Port     int
	Database string
	Username string
	Password string
}

// URL connects over TLS when the server offers it. Self-hosted MySQL often has a self-signed certificate, so it isn't verified.
func (s SendyDatabase) URL() string {
	return (&url.URL{
		Scheme:   "mysql",
		User:     url.UserPassword(s.Username, s.Password),
		Host:     net.JoinHostPort(s.Host, strconv.Itoa(s.Port)),
		Path:     "/" + s.Database,
		RawQuery: "tls=preferred&timeout=10s",
	}).String()
}

type SendyCounts struct {
	Lists       int
	Subscribers int
}

// CheckSendy connects to a Sendy database and counts what an import would bring in.
func CheckSendy(ctx context.Context, sendy SendyDatabase) (SendyCounts, error) {
	conn, err := services.From(ctx).OpenSendy(sendy.URL())
	if err != nil {
		return SendyCounts{}, err
	}
	defer conn.Close()

	var counts SendyCounts
	if counts.Lists, err = db.Table("lists").On(conn).Count(ctx); err != nil {
		return counts, sendyProblem(sendy, err)
	}
	if counts.Subscribers, err = db.Table("subscribers").On(conn).CountDistinct(ctx, "email"); err != nil {
		return counts, sendyProblem(sendy, err)
	}

	return counts, nil
}

func sendyProblem(sendy SendyDatabase, err error) error {
	switch db.FailureOf(err) {
	case db.ConnectionFailure:
		return &ImportProblem{fmt.Sprintf("Waystation couldn't sign in to %s on %s. Check the host, port, username and password.", sendy.Database, sendy.Host)}
	case db.MissingDatabase:
		return &ImportProblem{fmt.Sprintf("There's no database named %s on %s.", sendy.Database, sendy.Host)}
	}
	if strings.Contains(err.Error(), "doesn't exist") || strings.Contains(err.Error(), "no such table") {
		return &ImportProblem{sendy.Database + " doesn't look like a Sendy database. It has no lists or subscribers table."}
	}

	return err
}

func (run *importRun) sendyStep(ctx context.Context) (bool, error) {
	if run.imp.Credentials == nil {
		return false, &ImportProblem{"The Sendy database password is gone. Start the import again."}
	}
	options := run.imp.Options.V
	sendy := SendyDatabase{Host: options.Host, Port: options.Port, Database: options.Database, Username: options.Username, Password: run.imp.Credentials.Value}
	conn, err := services.From(ctx).OpenSendy(sendy.URL())
	if err != nil {
		return false, err
	}
	defer conn.Close()

	if run.cursor.Stage == "" {
		run.cursor.Stage = sendyStages[0]
	}

	var more bool
	switch run.cursor.Stage {
	case "lists":
		err = run.sendyLists(ctx, conn)
	case "subscribers":
		more, err = run.sendySubscribers(ctx, conn)
	case "templates":
		err = run.sendyTemplates(ctx, conn)
	}
	if err != nil {
		return false, sendyProblem(sendy, err)
	}

	index := slices.Index(sendyStages, run.cursor.Stage)
	if more {
		return false, nil
	}
	run.imp.Progress = float64(index+1) / float64(len(sendyStages))
	if index == len(sendyStages)-1 {
		return true, nil
	}
	run.cursor = models.ImportCursor{Stage: sendyStages[index+1]}

	return false, nil
}

func (run *importRun) sendyLists(ctx context.Context, conn *db.DB) error {
	type list struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}
	lists, err := db.Table("lists").On(conn).Select("id", "name").OrderBy("id").Get[list](ctx)
	if err != nil {
		return err
	}
	for _, list := range lists {
		if _, err := run.importList(ctx, strconv.FormatInt(list.ID, 10), strings.TrimSpace(list.Name)); err != nil {
			return err
		}
	}

	return nil
}

type sendySubscriber struct {
	ID           int64   `db:"id"`
	Name         *string `db:"name"`
	Email        string  `db:"email"`
	List         int64   `db:"list"`
	Unsubscribed bool    `db:"unsubscribed"`
	Bounced      bool    `db:"bounced"`
	Complaint    bool    `db:"complaint"`
}

// sendySubscribers imports one page of subscriber rows. Sendy keeps a row per list, so one person can appear more than once.
func (run *importRun) sendySubscribers(ctx context.Context, conn *db.DB) (bool, error) {
	const pageSize = 1000
	last, err := db.Table("subscribers").On(conn).Max[*int64](ctx, "id")
	if err != nil || last == nil {
		return false, err
	}
	after := int64(run.cursor.Row)
	rows, err := db.Table("subscribers").On(conn).
		Select("id", "name", "email", "list", "unsubscribed", "bounced", "complaint").
		WhereGt("id", after).
		OrderBy("id").
		Limit(pageSize).
		Get[sendySubscriber](ctx)
	if err != nil {
		return false, err
	}

	listIDs := []string{}
	for _, row := range rows {
		listIDs = append(listIDs, strconv.FormatInt(row.List, 10))
	}
	lists, err := run.lookup(ctx, ListsType, listIDs)
	if err != nil {
		return false, err
	}

	members := map[int64][]int64{}
	for _, row := range rows {
		sourceID := strconv.FormatInt(row.ID, 10)
		rec := contactRecord{Email: row.Email, SourceID: sourceID}
		if row.Name != nil && strings.TrimSpace(*row.Name) != "" {
			rec.Name = new(strings.TrimSpace(*row.Name))
		}
		contact, err := run.importContact(ctx, rec)
		if err != nil {
			return false, err
		}
		if contact == nil {
			continue
		}
		if listID, ok := lists[strconv.FormatInt(row.List, 10)]; ok {
			members[listID] = append(members[listID], contact.ID)
		}
		if err := run.sendySuppress(ctx, row); err != nil {
			return false, err
		}
	}

	for listID, contactIDs := range members {
		joining := db.Table("contacts").
			WhereIn("id", contactIDs).
			WhereNotIn("id", db.Table("list_members").Select("contact_id").WhereEq("list_id", listID))
		if err := addMembers(ctx, listID, joining, ViaImport, &run.imp.User.ID, date.Now(ctx)); err != nil {
			return false, err
		}
	}

	if len(rows) > 0 {
		run.cursor.Row = int(rows[len(rows)-1].ID)
	}
	run.imp.Progress = (float64(run.cursor.Row)/float64(*last) + 1) / float64(len(sendyStages))

	return len(rows) == pageSize, nil
}

func (run *importRun) sendySuppress(ctx context.Context, row sendySubscriber) error {
	var reason models.SuppressionReason
	switch {
	case row.Complaint:
		reason = models.Complaint
	case row.Bounced:
		reason = models.HardBounce
	case row.Unsubscribed:
		reason = models.Unsubscribed
	default:
		return nil
	}

	added, err := Suppress(ctx, NewSuppression{
		Email:      row.Email,
		Reason:     reason,
		SourceType: models.ImportSource,
		SourceName: "Sendy import",
		User:       run.imp.User,
	})
	if added {
		run.imp.Suppressed++
	}

	return err
}

var (
	sendyName        = regexp.MustCompile(`\[Name(,\s*fallback=[^\]]*)?\]`)
	sendyUnsubscribe = regexp.MustCompile(`(?is)<unsubscribe>(.*?)</unsubscribe>`)
)

// sendyTemplate swaps Sendy's tags for the merge fields that match them.
func sendyTemplate(html string) string {
	html = sendyUnsubscribe.ReplaceAllString(html, `<a href="{{unsubscribe_url}}">$1</a>`)
	html = sendyName.ReplaceAllString(html, "{{contact.first_name}}")

	return strings.NewReplacer("[Email]", "{{contact.email}}", "[unsubscribe]", "{{unsubscribe_url}}").Replace(html)
}

func (run *importRun) sendyTemplates(ctx context.Context, conn *db.DB) error {
	type template struct {
		ID   int64  `db:"id"`
		Name string `db:"template_name"`
		HTML string `db:"html_text"`
	}
	templates, err := db.Table("templates").On(conn).Select("id", "template_name", "html_text").OrderBy("id").Get[template](ctx)
	if err != nil {
		return err
	}

	for _, sendy := range templates {
		run.tally(TemplatesType)
		name := strings.TrimSpace(sendy.Name)
		taken, err := model.Query[models.Template]().WhereEq("name", name).Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			err := run.skip(ctx, skippedRecord{
				Kind: TemplatesType, Record: name, SourceID: strconv.FormatInt(sendy.ID, 10),
				Reason: models.AlreadyExists, Detail: "A template with this name already exists.",
			})
			if err != nil {
				return err
			}
			continue
		}

		created := models.Template{Name: name, HTML: sendyTemplate(sendy.HTML), UpdatedByID: &run.imp.User.ID}
		if err := model.Create(ctx, &created); err != nil {
			return err
		}
		run.tally(TemplatesType).Created++
	}

	return nil
}
