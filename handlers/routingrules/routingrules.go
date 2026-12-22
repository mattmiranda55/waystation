// Package routingrules adds, edits and deletes lead routing rules.
package routingrules

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type RuleForm struct {
	Name           string                    `json:"name"`
	Match          models.Match              `json:"match"`
	Conditions     []models.RoutingCondition `json:"conditions"`
	Method         models.RoutingMethod      `json:"method"`
	TeamID         *int64                    `json:"team_id"`
	IncludeManager bool                      `json:"include_manager"`
	UserID         *int64                    `json:"user_id"`
}

func (f *RuleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Enter a name for the rule."), rule.Max(255)),
		rule.Field(&f.Match, rule.Required, rule.In(models.MatchAll, models.MatchAny)),
		rule.Field(&f.Method, rule.Required, rule.In(models.RoundRobin, models.FixedUser)),
	)
}

func (f RuleForm) apply(rule *models.RoutingRule) {
	rule.Name = strings.TrimSpace(f.Name)
	rule.Match = f.Match
	rule.Conditions = db.NewJSON(f.Conditions)
	rule.Method = f.Method
	rule.TeamID = f.TeamID
	rule.IncludeManager = f.IncludeManager
	rule.UserID = f.UserID
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RuleForm]()
	if err != nil {
		return web.Fail(err)
	}

	routing := models.RoutingRule{Active: true}
	form.apply(&routing)
	if err := actions.CheckRule(r, &routing); err != nil {
		return web.Fail(err)
	}
	routing.Position, err = model.Query[models.RoutingRule]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &routing); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Added " + routing.Name, "color": "success"})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	routing, err := model.FromRoute[models.RoutingRule](r, "rule")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RuleForm]()
	if err != nil {
		return web.Fail(err)
	}

	// model.Update skips values the model already has, so the changes are saved through the rule as it was loaded.
	stored := routing
	form.apply(&routing)
	if err := actions.CheckRule(r, &routing); err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, &stored, db.Values{
		"name":            routing.Name,
		"match":           routing.Match,
		"conditions":      routing.Conditions,
		"method":          routing.Method,
		"team_id":         routing.TeamID,
		"include_manager": routing.IncludeManager,
		"user_id":         routing.UserID,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Saved " + routing.Name, "color": "success"})

	return web.Back()
}

// Destroy deletes the rule. Leads it routed keep their owner and the rule's name.
func Destroy(r *web.Request) *web.Response {
	routing, err := model.FromRoute[models.RoutingRule](r, "rule")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &routing); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": routing.Name + " deleted", "color": "neutral"})

	return web.Back()
}
