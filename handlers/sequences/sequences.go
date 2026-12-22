package sequences

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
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

var sorts = map[string]string{
	"name":               "name",
	"active_enrollments": "active_count",
	"reply_rate":         "reply_rate",
	"updated_at":         "updated_at",
}

type Filters struct {
	Status  string `json:"status"`
	Search  string `json:"search"`
	Sort    string `json:"sort"`
	PerPage int    `json:"per_page"`
}

func (f *Filters) Rules() validation.Rules {
	sortValues := []string{}
	for key := range sorts {
		sortValues = append(sortValues, key, "-"+key)
	}

	return validation.For(f,
		rule.Field(&f.Status, rule.In("all", "active", "paused", "draft")),
		rule.Field(&f.Sort, rule.In(sortValues...)),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Status: "all", Sort: "-updated_at", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Sequence]()
	if search := strings.TrimSpace(filters.Search); search != "" {
		query = query.WhereLike("name", "%"+search+"%", false)
	}

	counts := map[string]int{"all": 0}
	for _, status := range models.SequenceStatuses {
		count, err := query.WhereEq("status", status).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		counts[string(status)] = count
		counts["all"] += count
	}
	if filters.Status != "all" {
		query = query.WhereEq("status", filters.Status)
	}

	direction := map[bool]db.Direction{false: db.Asc, true: db.Desc}[strings.HasPrefix(filters.Sort, "-")]
	paginator, err := order.NullsLast(query.With("owner").WithCount("steps"), sorts[strings.TrimPrefix(filters.Sort, "-")], direction).
		OrderByDesc("id").
		Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}

	editable, err := models.EditableBy(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Sequences/Index", inertia.Props{
		"filters": filters,
		"counts":  counts,
		"sequences": tables.From(paginator, func(sequence models.Sequence) map[string]any {
			return map[string]any{
				"id":                 sequence.ID,
				"name":               displayName(sequence.Name),
				"status":             sequence.Status,
				"owner":              props.UserRef(sequence.Owner),
				"steps_count":        *sequence.StepsCount,
				"active_enrollments": sequence.ActiveCount,
				"total_enrollments":  sequence.EnrolledCount,
				"reply_rate":         sequence.ReplyRate,
				"can_edit":           editable.Allows(&sequence.OwnerID),
				"updated_at":         sequence.UpdatedAt,
			}
		}),
	})
}

// Store starts an empty draft and opens the builder.
func Store(r *web.Request) *web.Response {
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	sequence := models.Sequence{
		Status: models.SequenceDraft, OwnerID: models.CurrentUser(r).ID, StopOnReply: true,
		TrackOpens: settings.TrackOpens, TrackClicks: settings.TrackClicks,
	}
	if err := model.Create(r, &sequence); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/sequences/%d/edit", sequence.ID))
}

type stepSummary struct {
	Number      int             `json:"number"`
	Type        models.StepType `json:"type"`
	Label       string          `json:"label"`
	BusinessDay int             `json:"business_day"`
	Sent        int             `json:"sent"`
	Opened      *int            `json:"opened"`
	Clicked     *int            `json:"clicked"`
	Replied     *int            `json:"replied"`
	Completed   *int            `json:"completed"`
	Fillable    bool            `json:"fillable"`
	Templates   []templateCount `json:"templates"`
}

// templateCount is how one template did on a fillable step.
type templateCount struct {
	Name string `json:"name"`
	actions.MessageCounts
}

var ExportColumns = []props.ExportColumn{
	{Key: "email", Label: "Email"},
	{Key: "name", Label: "Name"},
	{Key: "company", Label: "Company"},
	{Key: "owner", Label: "Owner"},
	{Key: "status", Label: "Status"},
	{Key: "current_step", Label: "Step"},
	{Key: "enrolled_at", Label: "Enrolled"},
	{Key: "replied_at", Label: "Replied"},
	{Key: "note", Label: "Note"},
}

func Show(r *web.Request) *web.Response {
	sequence, err := model.Query[models.Sequence]().With("owner").FromRoute(r, "sequence")
	if err != nil {
		return web.Fail(err)
	}
	if sequence.Status == models.SequenceDraft {
		return web.Redirect(fmt.Sprintf("/sequences/%d/edit", sequence.ID))
	}

	filters := EnrollmentFilters{Status: "all", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	steps, err := actions.SequenceSteps(r, sequence.ID)
	if err != nil {
		return web.Fail(err)
	}
	summaries := []stepSummary{}
	number, day := 0, 1
	for _, step := range steps {
		if step.Type == models.WaitStep {
			day += step.Days
			continue
		}
		number++
		summary := stepSummary{Number: number, Type: step.Type, Label: step.Title, BusinessDay: day, Fillable: step.Fillable}
		if step.Type == models.EmailStep {
			summary.Label = step.Subject
			if step.SalesTemplateID != nil {
				name, err := db.Table("sales_templates").WhereEq("id", *step.SalesTemplateID).Value[string](r, "name")
				if err != nil {
					return web.Fail(err)
				}
				summary.Label = name
			}
			if summary.Label == "" {
				summary.Label = "Reply in the same thread"
			}
			if step.Fillable {
				if summary.Templates, err = templateCounts(r, step.ID); err != nil {
					return web.Fail(err)
				}
			}
			counts, err := actions.CountMessages(r, db.Table("sequence_messages").WhereEq("sequence_step_id", step.ID))
			if err != nil {
				return web.Fail(err)
			}
			summary.Sent, summary.Replied = counts.Sent, &counts.Replied
			if sequence.TrackOpens || counts.Opened > 0 {
				summary.Opened = &counts.Opened
			}
			if sequence.TrackClicks || counts.Clicked > 0 {
				summary.Clicked = &counts.Clicked
			}
		} else {
			created := db.Table("tasks").WhereEq("sequence_step_id", step.ID)
			if summary.Sent, err = created.Count(r); err != nil {
				return web.Fail(err)
			}
			completed, err := created.WhereNotNull("completed_at").Count(r)
			if err != nil {
				return web.Fail(err)
			}
			summary.Completed = &completed
		}
		summaries = append(summaries, summary)
	}

	enrollments, err := Enrollments(sequence.ID, filters).Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	editable, err := models.EditableBy(r, user)
	if err != nil {
		return web.Fail(err)
	}
	canEdit := editable.Allows(&sequence.OwnerID)
	rows := tables.From(enrollments, func(enrollment models.Enrollment) enrollmentRow {
		row := toEnrollmentRow(enrollment, number)
		running := enrollment.Status == models.EnrollmentActive || enrollment.Status == models.EnrollmentPaused
		row.CanUnenroll = running && (canEdit || editable.Allows(enrollment.Contact.OwnerID))

		return row
	})

	segments, err := enrollSegments(r, user)
	if err != nil {
		return web.Fail(err)
	}
	options, err := contactOptions(r, user, filters.ContactSearch)
	if err != nil {
		return web.Fail(err)
	}
	reps, err := model.Query[models.User]().
		WhereEq("status", models.Active).
		WhereIn("id", db.Table("mailboxes").Select("user_id").WhereEq("status", models.MailboxConnected)).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	repRefs := make([]props.Ref, len(reps))
	for i, rep := range reps {
		repRefs[i] = props.Ref{ID: rep.ID, Name: rep.Name}
	}
	departure, err := pausedForDeparture(r, sequence.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Sequences/Show", inertia.Props{
		"sequence": map[string]any{
			"id":          sequence.ID,
			"name":        displayName(sequence.Name),
			"status":      sequence.Status,
			"owner":       props.UserRef(sequence.Owner),
			"steps_count": number,
			"created_at":  sequence.CreatedAt,
			"can_edit":    canEdit,
		},
		"stats": map[string]int{
			"enrolled": sequence.EnrolledCount,
			"active":   sequence.ActiveCount,
			"replied":  sequence.RepliedCount,
			"bounced":  sequence.BouncedCount,
			"finished": sequence.FinishedCount,
		},
		"steps":              summaries,
		"pausedForDeparture": departure,
		"filters":            filters,
		"enrollments":        rows,
		"segments":           segments,
		"contactOptions":     options,
		"reps":               repRefs,
		"exportColumns":      ExportColumns,
		"timezone":           user.Timezone,
		"plan": inertia.Optional(func(ctx context.Context) (map[string]any, error) {
			return planProps(r, sequence.ID, filters.Plan)
		}),
	})
}

type EnrollmentFilters struct {
	Status        string `json:"status"`
	Search        string `json:"search"`
	Sort          string `json:"sort"`
	PerPage       int    `json:"per_page"`
	ContactSearch string `json:"contact_search"`
	Plan          int64  `json:"plan"`
}

func (f *EnrollmentFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In("all", "active", "replied", "finished", "paused", "bounced", "unsubscribed")),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

// Enrollments is the sequence's enrollments that match the filters, newest first.
func Enrollments(sequenceID int64, filters EnrollmentFilters) *model.Builder[models.Enrollment] {
	query := model.Query[models.Enrollment]().
		With("contact.company", "contact.owner").
		WhereEq("sequence_id", sequenceID).
		WhereNe("status", models.EnrollmentUnenrolled)
	if filters.Status != "all" {
		query = query.WhereEq("status", filters.Status)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		contacts := db.Table("contacts").Select("id").WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		})
		query = query.WhereIn("contact_id", contacts)
	}

	return query.OrderByDesc("id")
}

type enrollmentRow struct {
	ID          int64                   `json:"id"`
	Contact     map[string]any          `json:"contact"`
	Company     *props.Ref              `json:"company"`
	Owner       map[string]any          `json:"owner"`
	CurrentStep int                     `json:"current_step"`
	Status      models.EnrollmentStatus `json:"status"`
	Note        *string                 `json:"note"`
	NextStepAt  *time.Time              `json:"next_step_at"`
	CanUnenroll bool                    `json:"can_unenroll"`
}

func toEnrollmentRow(enrollment models.Enrollment, steps int) enrollmentRow {
	contact := enrollment.Contact
	row := enrollmentRow{
		ID:          enrollment.ID,
		Contact:     map[string]any{"id": contact.ID, "name": contact.DisplayName(), "email": contact.Email},
		CurrentStep: enrollment.CurrentStep(steps),
		Status:      enrollment.Status,
		Note:        enrollment.Note,
		NextStepAt:  enrollment.NextStepAt,
	}
	if contact.Company != nil {
		row.Company = &props.Ref{ID: contact.Company.ID, Name: contact.Company.Name}
	}
	if contact.Owner != nil {
		row.Owner = map[string]any{"id": contact.Owner.ID, "name": contact.Owner.Name, "active": contact.Owner.Status == models.Active}
	}

	return row
}

func enrollSegments(r *web.Request, user *models.User) ([]map[string]any, error) {
	segments, err := model.Query[models.List]().WhereEq("kind", models.SegmentList).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	editable, err := models.EditableBy(r, user)
	if err != nil {
		return nil, err
	}

	rows := make([]map[string]any, len(segments))
	for i, segment := range segments {
		members := db.Table("contacts").WhereIn("contacts.id", db.Table("list_members").Select("contact_id").WhereEq("list_id", segment.ID))
		total, err := members.Count(r)
		if err != nil {
			return nil, err
		}
		enrollable, err := actions.Enrollable(members, editable).Count(r)
		if err != nil {
			return nil, err
		}
		rows[i] = map[string]any{"id": segment.ID, "name": segment.Name, "contacts": total, "skipped": total - enrollable}
	}

	return rows, nil
}

func contactOptions(r *web.Request, user *models.User, search string) ([]map[string]any, error) {
	editable, err := models.EditableBy(r, user)
	if err != nil {
		return nil, err
	}
	query := model.Query[models.Contact]().WhereNull("hidden_at").With("owner").OrderBy("sort_name").Limit(50)
	if !editable.All {
		query = query.WhereIn("owner_id", editable.Owners)
	}
	if search = strings.TrimSpace(search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		})
	}
	contacts, err := query.Get(r)
	if err != nil {
		return nil, err
	}
	skips, err := actions.EnrollmentSkips(r, contacts, user)
	if err != nil {
		return nil, err
	}

	options := make([]map[string]any, len(contacts))
	for i, contact := range contacts {
		owner := "no one"
		if contact.Owner != nil {
			owner = contact.Owner.Name
		}
		option := map[string]any{"id": contact.ID, "name": contact.DisplayName(), "email": contact.Email, "owner": owner, "skip": nil, "skip_detail": nil}
		if skip, ok := skips[contact.ID]; ok {
			option["skip"] = skip.Reason
			if skip.Detail != "" {
				option["skip_detail"] = skip.Detail
			}
		}
		options[i] = option
	}

	return options, nil
}

// pausedForDeparture is the first rep who left with contacts paused in this sequence, so the page can offer to reassign them.
func pausedForDeparture(r *web.Request, sequenceID int64) (any, error) {
	paused := func() *db.Query {
		return db.Table("enrollments").
			WhereEq("sequence_id", sequenceID).
			WhereEq("status", models.EnrollmentPaused).
			WhereEq("note", actions.OwnerLeft)
	}
	owner, err := model.Query[models.User]().
		WhereIn("id", db.Table("contacts").Select("owner_id").WhereIn("id", paused().Select("contact_id"))).
		OrderBy("name").
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	count, err := paused().WhereIn("contact_id", db.Table("contacts").Select("id").WhereEq("owner_id", owner.ID)).Count(r)
	if err != nil {
		return nil, err
	}

	return map[string]any{"user": props.Ref{ID: owner.ID, Name: owner.Name}, "count": count}, nil
}

func Edit(r *web.Request) *web.Response {
	sequence, err := model.Query[models.Sequence]().With("owner").FromRoute(r, "sequence")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateSequence(&sequence)); err != nil {
		return web.Fail(err)
	}

	steps, err := actions.SequenceSteps(r, sequence.ID)
	if err != nil {
		return web.Fail(err)
	}
	fields, err := actions.SequenceMergeFields(r)
	if err != nil {
		return web.Fail(err)
	}
	templates, err := actions.BankOptions(r, 0, time.Now())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Sequences/Edit", inertia.Props{
		"templates": templates,
		"sequence": map[string]any{
			"id":                 sequence.ID,
			"name":               sequence.Name,
			"status":             sequence.Status,
			"owner":              props.UserRef(sequence.Owner),
			"active_enrollments": sequence.ActiveCount,
		},
		"steps": actions.StepInputs(steps),
		"settings": map[string]bool{
			"stop_on_reply":             sequence.StopOnReply,
			"unenroll_company_on_reply": sequence.UnenrollCompanyOnReply,
			"include_unsubscribe_link":  sequence.IncludeUnsubscribeLink,
			"track_opens":               sequence.TrackOpens,
			"track_clicks":              sequence.TrackClicks,
		},
		"mergeFields": fields,
	})
}

func Update(r *web.Request) *web.Response {
	sequence, err := model.FromRoute[models.Sequence](r, "sequence")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateSequence(&sequence)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[actions.SequenceChanges]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveSequence(r, &sequence, form); err != nil {
		return web.Fail(err)
	}

	title := "Changes saved"
	if sequence.Status == models.SequenceDraft {
		title = "Draft saved"
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}

func displayName(name string) string {
	if name == "" {
		return "Untitled sequence"
	}

	return name
}

func templateCounts(ctx context.Context, stepID int64) ([]templateCount, error) {
	sent := db.Table("sequence_messages").WhereEq("sequence_step_id", stepID)
	ids, err := sent.WhereNotNull("sales_template_id").Distinct().Pluck[int64](ctx, "sales_template_id")
	if err != nil {
		return nil, err
	}
	templates, err := model.Query[models.SalesTemplate]().WhereIn("id", ids).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	counts := make([]templateCount, len(templates))
	for i, template := range templates {
		counts[i].Name = template.Name
		if counts[i].MessageCounts, err = actions.CountMessages(ctx, sent.WhereEq("sales_template_id", template.ID)); err != nil {
			return nil, err
		}
	}

	return counts, nil
}

// planProps is one contact's steps in this sequence, for the rep to change their fillable steps.
func planProps(r *web.Request, sequenceID, enrollmentID int64) (map[string]any, error) {
	if enrollmentID == 0 {
		return nil, nil
	}
	enrollment, err := model.Query[models.Enrollment]().With("contact").WhereEq("sequence_id", sequenceID).Find(r, enrollmentID)
	if err != nil {
		return nil, err
	}
	canChange, err := auth.Allows(r, models.CurrentUser(r), models.UpdateContact(enrollment.Contact))
	if err != nil {
		return nil, err
	}
	rows, err := actions.EnrollmentPlan(r, &enrollment)
	if err != nil {
		return nil, err
	}
	templates, err := actions.BankOptions(r, enrollment.ContactID, time.Now())
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"enrollment_id": enrollment.ID,
		"contact":       props.Ref{ID: enrollment.Contact.ID, Name: enrollment.Contact.DisplayName()},
		"can_change":    canChange,
		"steps":         rows,
		"templates":     templates,
	}, nil
}

// Destroy deletes a sequence nobody was ever enrolled in. Others keep their report and can be paused.
func Destroy(r *web.Request) *web.Response {
	sequence, err := model.FromRoute[models.Sequence](r, "sequence")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateSequence(&sequence)); err != nil {
		return web.Fail(err)
	}
	deleted, err := db.Table("sequences").
		WhereEq("id", sequence.ID).
		WhereNotIn("id", db.Table("enrollments").Select("sequence_id")).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	name := displayName(sequence.Name)
	if deleted == 0 {
		inertia.Flash(r, "toast", map[string]string{"title": name + " wasn't deleted", "description": "Contacts have been enrolled in it. Pause it instead.", "color": "error"})
		return web.Back()
	}

	inertia.Flash(r, "toast", map[string]string{"title": name + " deleted", "color": "success"})

	return web.Redirect("/sequences")
}
