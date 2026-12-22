package contacts

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/order"
	"app/support/props"
	"app/support/tables"
)

var sorts = []string{"name", "-name", "lifecycle_stage", "-lifecycle_stage", "last_activity_at", "-last_activity_at"}

type Filters struct {
	Search    string                `json:"search"`
	Stage     models.LifecycleStage `json:"stage"`
	Owners    []int64               `json:"owners"`
	Tags      []string              `json:"tags"`
	Companies []int64               `json:"companies"`
	Sort      string                `json:"sort"`
	PerPage   int                   `json:"per_page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Stage, rule.In(models.LifecycleStages...)),
		rule.Field(&f.Sort, rule.In(sorts...)),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

type row struct {
	ID             int64                 `json:"id"`
	Name           string                `json:"name"`
	Email          string                `json:"email"`
	Company        *props.Ref            `json:"company"`
	LifecycleStage models.LifecycleStage `json:"lifecycle_stage"`
	Owner          *props.Ref            `json:"owner"`
	Tags           []string              `json:"tags"`
	LastActivity   *string               `json:"last_activity"`
	LastActivityAt *time.Time            `json:"last_activity_at"`
	Suppressed     bool                  `json:"suppressed"`
	CanEdit        bool                  `json:"can_edit"`
}

var ExportColumns = []props.ExportColumn{
	{Key: "email", Label: "Email"},
	{Key: "name", Label: "Name"},
	{Key: "job_title", Label: "Job title"},
	{Key: "company", Label: "Company"},
	{Key: "lifecycle_stage", Label: "Lifecycle stage"},
	{Key: "owner", Label: "Owner"},
	{Key: "tags", Label: "Tags"},
	{Key: "source", Label: "Source"},
	{Key: "created_at", Label: "Created"},
	{Key: "last_activity_at", Label: "Last activity"},
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Sort: "-last_activity_at", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	paginator, err := sorted(Filtered(filters).With("company", "owner", "tags"), filters.Sort).
		Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	counts := map[models.LifecycleStage]int{}
	everyStage := filters
	everyStage.Stage = ""
	for _, stage := range models.LifecycleStages {
		count, err := Filtered(everyStage).WhereEq("lifecycle_stage", stage).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		counts[stage] = int(count)
	}

	owners, err := props.Owners(r)
	if err != nil {
		return web.Fail(err)
	}
	tags, err := props.TagNames(r)
	if err != nil {
		return web.Fail(err)
	}
	chosen, err := model.Query[models.Company]().WhereIn("id", filters.Companies).OrderBy("normalized_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	filterCompanies := make([]props.Ref, len(chosen))
	for i, company := range chosen {
		filterCompanies[i] = *props.CompanyRef(&company)
	}
	columns, err := props.ExportColumns(r, models.ContactField, ExportColumns)
	if err != nil {
		return web.Fail(err)
	}
	lists, err := editableLists(r)
	if err != nil {
		return web.Fail(err)
	}

	suppressed, err := actions.SuppressedContacts(r, paginator.Items())
	if err != nil {
		return web.Fail(err)
	}

	editable, err := models.EditableBy(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Contacts/Index", inertia.Props{
		"filters":         filters,
		"owners":          owners,
		"tags":            tags,
		"companies":       inertia.Optional(props.Companies),
		"filterCompanies": filterCompanies,
		"lists":           lists,
		"exportColumns":   columns,
		"stageCounts":     props.StageCounts(counts),
		"contacts": tables.From(paginator, func(contact models.Contact) row {
			return row{
				ID:             contact.ID,
				Name:           contact.DisplayName(),
				Email:          contact.Email,
				Company:        props.CompanyRef(contact.Company),
				LifecycleStage: contact.LifecycleStage,
				Owner:          props.UserRef(contact.Owner),
				Tags:           tagNames(contact.Tags),
				LastActivity:   contact.LastActivity,
				LastActivityAt: contact.LastActivityAt,
				Suppressed:     suppressed[contact.ID],
				CanEdit:        editable.Allows(contact.OwnerID),
			}
		}),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.NewContact]()
	if err != nil {
		return web.Fail(err)
	}

	contact, err := actions.CreateContact(r, form)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Contact created", "color": "success"})

	return web.Redirect(fmt.Sprintf("/contacts/%d", contact.ID))
}

type Activity struct {
	ID     string    `json:"id"`
	Type   string    `json:"type"`
	Title  string    `json:"title"`
	Detail *string   `json:"detail"`
	Link   *Link     `json:"link"`
	At     time.Time `json:"at"`
	Actor  *string   `json:"actor"`
	// NoteID is set on notes the signed-in user can edit.
	NoteID *int64 `json:"note_id"`
	note   *models.Note
}

type Link struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

type colleague struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	JobTitle    *string `json:"job_title"`
	ReportsToID *int64  `json:"reports_to_id"`
}

type openTask struct {
	ID          int64           `json:"id"`
	Type        models.TaskType `json:"type"`
	Title       string          `json:"title"`
	DueAt       *time.Time      `json:"due_at"`
	Overdue     bool            `json:"overdue"`
	CanComplete bool            `json:"can_complete"`
	Sequence    *props.Ref      `json:"sequence"`
}

func Show(r *web.Request) *web.Response {
	contact, err := model.Query[models.Contact]().With("company", "owner", "tags").FromRoute(r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	custom, err := props.CustomValues(r, models.ContactField, contact.CustomFields.V)
	if err != nil {
		return web.Fail(err)
	}
	fields, err := props.CustomInputs(r, models.ContactField, contact.CustomFields.V)
	if err != nil {
		return web.Fail(err)
	}

	owners, err := props.Owners(r)
	if err != nil {
		return web.Fail(err)
	}

	canEdit, err := auth.Can(r, models.UpdateContact(&contact))
	if err != nil {
		return web.Fail(err)
	}

	colleagues := []colleague{}
	var reportsTo *props.Ref
	if contact.CompanyID != nil {
		atCompany, err := model.Query[models.Contact]().
			WhereNull("hidden_at").
			WhereEq("company_id", *contact.CompanyID).
			WhereNe("id", contact.ID).
			OrderBy("sort_name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, other := range atCompany {
			colleagues = append(colleagues, colleague{ID: other.ID, Name: other.DisplayName(), JobTitle: other.JobTitle, ReportsToID: other.ReportsToID})
			if contact.ReportsToID != nil && other.ID == *contact.ReportsToID {
				reportsTo = &props.Ref{ID: other.ID, Name: other.DisplayName()}
			}
		}
	}

	editable, err := models.EditableBy(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	tasks, err := order.NullsLast(model.Query[models.Task]().
		WhereEq("contact_id", contact.ID).
		WhereNull("completed_at"), "due_at", db.Asc).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	enrollments, err := contactEnrollments(r, &contact, editable)
	if err != nil {
		return web.Fail(err)
	}
	drips, err := contactDrips(r, &contact)
	if err != nil {
		return web.Fail(err)
	}
	sequences, err := enrollableSequences(r)
	if err != nil {
		return web.Fail(err)
	}
	startDay, err := today(r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	open := make([]openTask, len(tasks))
	for i, task := range tasks {
		open[i] = openTask{
			ID:      task.ID,
			Type:    task.Type,
			Title:   task.Title,
			DueAt:   task.DueAt,
			Overdue: task.DueAt != nil && task.DueAt.Before(now),

			CanComplete: editable.Allows(&task.AssigneeID),
		}
		for _, enrollment := range enrollments {
			if task.EnrollmentID != nil && *task.EnrollmentID == enrollment.ID {
				open[i].Sequence = &enrollment.Sequence
			}
		}
	}

	timeline, err := Timeline(r, &contact)
	if err != nil {
		return web.Fail(err)
	}
	for i, item := range timeline {
		if item.note != nil && editable.Allows(item.note.UserID) {
			timeline[i].NoteID = &item.note.ID
		}
	}

	lists, err := editableLists(r)
	if err != nil {
		return web.Fail(err)
	}

	memberships, err := db.Table("list_members").
		Join("lists", "lists.id", "=", "list_members.list_id").
		Select("lists.id", "lists.name", "lists.kind", "list_members.joined_at").
		WhereEq("list_members.contact_id", contact.ID).
		OrderBy("lists.name").
		Get[membership](r)
	if err != nil {
		return web.Fail(err)
	}

	suppression, err := actions.FindSuppression(r, contact.Email)
	if err != nil {
		return web.Fail(err)
	}
	var suppressed any
	if suppression != nil {
		suppressed = map[string]any{
			"id":            suppression.ID,
			"reason":        suppression.Reason,
			"source":        suppression.SourceName,
			"suppressed_at": suppression.SuppressedAt,
		}
	}

	choices, err := actions.Subscriptions(r, &contact)
	if err != nil {
		return web.Fail(err)
	}
	subscriptions := make([]map[string]any, len(choices))
	for i, choice := range choices {
		status := "subscribed"
		if choice.ChangedAt == nil {
			status = "unspecified"
		} else if !choice.Subscribed {
			status = "unsubscribed"
		}
		subscriptions[i] = map[string]any{"id": choice.ID, "name": choice.Name, "status": status, "at": choice.ChangedAt}
	}

	var company map[string]any
	if contact.Company != nil {
		company = map[string]any{"id": contact.Company.ID, "name": contact.Company.Name, "domain": contact.Company.Domain}
	}

	engagement, err := contactEngagement(r, contact.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Contacts/Show", inertia.Props{
		"contact": map[string]any{
			"id":              contact.ID,
			"name":            contact.DisplayName(),
			"full_name":       contact.Name,
			"email":           contact.Email,
			"company":         company,
			"job_title":       contact.JobTitle,
			"reports_to":      reportsTo,
			"owner":           props.UserRef(contact.Owner),
			"lifecycle_stage": contact.LifecycleStage,
			"source":          contact.Source,
			"tags":            tagNames(contact.Tags),
			"created_at":      contact.CreatedAt,
			"custom":          custom,
			"hidden_at":       contact.HiddenAt,
			"engagement":      engagement,
		},
		"suppression":   suppressed,
		"can_edit":      canEdit,
		"fields":        fields,
		"tags":          inertia.Optional(props.TagNames),
		"companies":     inertia.Optional(props.Companies),
		"owners":        owners,
		"colleagues":    colleagues,
		"subscriptions": subscriptions,
		"memberships":   memberships,
		"lists":         lists,
		"enrollments":   enrollments,
		"drips":         drips,
		"can_market":    models.CurrentUser(r).CanManageMarketing(),
		"sequences":     sequences,
		"today":         startDay,
		"tasks":         open,
		"activity":      timeline,
	})
}

type membership struct {
	ID       int64           `json:"id"`
	Name     string          `json:"name"`
	Kind     models.ListKind `json:"type"`
	JoinedAt time.Time       `json:"joined_at"`
}

// editableLists are the static lists the current user may add contacts to.
func editableLists(r *web.Request) ([]props.Ref, error) {
	if !models.CurrentUser(r).CanManageMarketing() {
		return []props.Ref{}, nil
	}
	query := model.Query[models.List]().WhereEq("kind", models.StaticList).OrderBy("name")

	lists, err := query.Get(r)
	if err != nil {
		return nil, err
	}

	refs := make([]props.Ref, len(lists))
	for i, list := range lists {
		refs[i] = props.Ref{ID: list.ID, Name: list.Name}
	}

	return refs, nil
}

func Update(r *web.Request) *web.Response {
	contact, err := model.Query[models.Contact]().With("tags").FromRoute(r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateContact(&contact)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[actions.ContactChanges]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateContact(r, &contact, form); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteContact(&contact)); err != nil {
		return web.Fail(err)
	}

	if err := actions.DeleteContact(r, &contact, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Deleted " + contact.DisplayName()})

	return web.Redirect("/contacts")
}

// Timeline merges the contact's notes and lifecycle changes into one timeline, newest first.
func Timeline(r *web.Request, contact *models.Contact) ([]Activity, error) {
	notes, err := model.Query[models.Note]().With("user").WhereEq("contact_id", contact.ID).Get(r)
	if err != nil {
		return nil, err
	}

	changes, err := model.Query[models.LifecycleChange]().WhereEq("contact_id", contact.ID).Get(r)
	if err != nil {
		return nil, err
	}

	userIDs := []int64{}
	for _, change := range changes {
		if change.UserID != nil {
			userIDs = append(userIDs, *change.UserID)
		}
	}
	users, err := model.Query[models.User]().WhereIn("id", userIDs).Get(r)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	for _, user := range users {
		names[user.ID] = user.Name
	}

	items := []Activity{{ID: "created", Type: "created", Title: "Contact created", At: contact.CreatedAt}}
	if contact.Source != nil {
		items[0].Detail = new("Source: " + *contact.Source)
	}

	for _, note := range notes {
		item := Activity{ID: fmt.Sprintf("note-%d", note.ID), Type: "note", Title: "Note", Detail: &note.Body, At: note.CreatedAt, note: &note}
		if note.User != nil {
			item.Actor = &note.User.Name
		}
		items = append(items, item)
	}

	for _, change := range changes {
		if change.FromStage == nil {
			continue
		}
		item := Activity{
			ID:    fmt.Sprintf("lifecycle-%d", change.ID),
			Type:  "lifecycle",
			Title: fmt.Sprintf("Lifecycle stage changed from %s to %s", change.FromStage.Label(), change.ToStage.Label()),
			At:    change.ChangedAt,
		}
		if change.UserID != nil {
			item.Actor = new(names[*change.UserID])
		}
		items = append(items, item)
	}

	mail, err := contactMail(r, contact)
	if err != nil {
		return nil, err
	}
	items = append(items, mail...)

	slices.SortStableFunc(items, func(a, b Activity) int {
		return b.At.Compare(a.At)
	})

	return items, nil
}

// contactMail is the sequence email sent to the contact and the mail they sent back.
func contactMail(r *web.Request, contact *models.Contact) ([]Activity, error) {
	sent, err := model.Query[models.SequenceMessage]().With("enrollment.sequence", "user").WhereEq("contact_id", contact.ID).Get(r)
	if err != nil {
		return nil, err
	}
	received, err := model.Query[models.InboundMessage]().WhereEq("contact_id", contact.ID).Get(r)
	if err != nil {
		return nil, err
	}

	items := []Activity{}
	for _, message := range sent {
		item := Activity{
			ID:    fmt.Sprintf("sent-%d", message.ID),
			Type:  "sent",
			Title: "Sequence email sent: " + message.Subject,
			At:    message.SentAt,
		}
		if sequence := message.Enrollment.Sequence; sequence != nil {
			item.Link = &Link{Label: sequence.Name, Href: fmt.Sprintf("/sequences/%d", sequence.ID)}
		}
		if message.User != nil {
			item.Actor = &message.User.Name
		}
		items = append(items, item)
		if message.OpenedAt != nil && !message.MachineOpen {
			items = append(items, Activity{
				ID: fmt.Sprintf("opened-%d", message.ID), Type: "open", Title: "Opened sequence email: " + message.Subject,
				Link: item.Link, At: *message.OpenedAt,
			})
		}
		if message.ClickedAt != nil {
			items = append(items, Activity{
				ID: fmt.Sprintf("clicked-%d", message.ID), Type: "click", Title: "Clicked a link in sequence email: " + message.Subject,
				Link: item.Link, At: *message.ClickedAt,
			})
		}
	}
	for _, message := range received {
		kind, title := "received", "Email received: "
		switch {
		case message.AutoReply:
			title = "Automatic reply received: "
		case message.Bounce != nil && *message.Bounce == models.PermanentBounce:
			kind, title = "bounce", "Sequence email bounced: "
		case message.Bounce != nil:
			kind, title = "bounce", "Sequence email delayed or refused: "
		}
		items = append(items, Activity{
			ID:     fmt.Sprintf("received-%d", message.ID),
			Type:   kind,
			Title:  title + message.Subject,
			Detail: &message.Preview,
			At:     message.ReceivedAt,
		})
	}

	return items, nil
}

// contactEngagement is when the contact was last sent, opened and clicked any broadcast, drip or sequence email.
func contactEngagement(ctx context.Context, contactID int64) (map[string]*time.Time, error) {
	engagement := map[string]*time.Time{"last_sent_at": nil, "last_opened_at": nil, "last_clicked_at": nil}
	for _, table := range []string{"broadcast_recipients", "drip_deliveries", "sequence_messages"} {
		mail := db.Table(table).WhereEq("contact_id", contactID)
		latest := map[string]struct {
			query  *db.Query
			column string
		}{
			"last_sent_at":    {mail, "sent_at"},
			"last_opened_at":  {mail.WhereEq("machine_open", false), "opened_at"},
			"last_clicked_at": {mail, "clicked_at"},
		}
		for key, find := range latest {
			at, err := find.query.Max[*time.Time](ctx, find.column)
			if err != nil {
				return nil, err
			}
			if at != nil && (engagement[key] == nil || at.After(*engagement[key])) {
				engagement[key] = at
			}
		}
	}

	return engagement, nil
}

// Filtered is the contacts the filters match, leaving out those whose lead was rejected.
func Filtered(filters Filters) *model.Builder[models.Contact] {
	query := model.Query[models.Contact]().WhereNull("hidden_at")

	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		companies := db.Table("companies").Select("id").WhereLike("name", pattern, false)
		query = query.WhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
					return q.WhereIn("company_id", companies)
				})
		})
	}
	if filters.Stage != "" {
		query = query.WhereEq("lifecycle_stage", filters.Stage)
	}
	if len(filters.Owners) > 0 {
		query = query.WhereIn("owner_id", filters.Owners)
	}
	if len(filters.Companies) > 0 {
		query = query.WhereIn("company_id", filters.Companies)
	}
	if len(filters.Tags) > 0 {
		tagged := db.Table("contact_tag").
			Join("tags", "tags.id", "=", "contact_tag.tag_id").
			WhereIn("tags.name", filters.Tags).
			Select("contact_tag.contact_id")
		query = query.WhereIn("id", tagged)
	}

	return query
}

func sorted(query *model.Builder[models.Contact], sort string) *model.Builder[models.Contact] {
	column, desc := strings.CutPrefix(sort, "-")
	direction := map[bool]db.Direction{false: db.Asc, true: db.Desc}[desc]

	switch column {
	case "name":
		query = query.OrderByDirection("sort_name", direction)
	case "lifecycle_stage":
		stages := []any{}
		for _, stage := range models.LifecycleStages {
			stages = append(stages, stage)
		}
		if desc {
			slices.Reverse(stages)
		}
		query = query.InOrderOf("lifecycle_stage", stages...)
	case "last_activity_at":
		query = order.NullsLast(query, "last_activity_at", direction)
	}

	return query.OrderBy("id")
}

func tagNames(tags []models.Tag) []string {
	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = tag.Name
	}
	slices.SortFunc(names, func(a, b string) int { return cmp.Compare(strings.ToLower(a), strings.ToLower(b)) })

	return names
}
