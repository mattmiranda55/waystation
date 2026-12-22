// Package segmentpreviews counts the contacts a segment's rules would match while someone edits them.
package segmentpreviews

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	var rules models.SegmentRules
	if err := r.BindInto(&rules); err != nil {
		return web.Fail(err)
	}

	fields, err := actions.SegmentRuleFields(r)
	if err != nil {
		return web.Fail(err)
	}

	preview, err := actions.PreviewSegment(r, rules, fields)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(preview)
}
