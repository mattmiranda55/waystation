package middleware

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// EmbedSessionHeader carries an embedded view's session ID on every request after the first.
const EmbedSessionHeader = "X-Embed-Session"

// Embed signs in an embedded view: the first load with the host app's token, later requests with the session ID it
// got back. A user token acts as that user. A read-only token has no user.
type Embed struct{}

type embedKey struct{}

// EmbedVisit is the session an embedded view runs under, and the ID the page sends back.
type EmbedVisit struct {
	Session   models.EmbedSession
	SessionID string
}

func (Embed) Handle(r *web.Request, next web.Next) *web.Response {
	visit, err := startVisit(r)
	if refusal, ok := errors.AsType[*actions.EmbedRefusal](err); ok {
		return unavailable(refusal.Message, http.StatusUnauthorized).WithHeader("Content-Security-Policy", "frame-ancestors *")
	}
	if err != nil {
		return web.Fail(err)
	}

	// A read-only visit has no current user.
	ctx := auth.WithUser(context.WithValue(r.Context(), embedKey{}, visit), visit.Session.User)
	r = r.WithContext(ctx)
	inertia.Share(r, "embed", inertia.Props{"session": visit.SessionID, "read_only": visit.Session.User == nil})

	res := next(r)
	refusal, refused := errors.AsType[*actions.EmbedRefusal](res.Cause())
	switch {
	case refused:
		res = unavailable(refusal.Message, http.StatusForbidden)
	case res.Status == http.StatusNotFound:
		res = unavailable("Waystation can't find this record. It may have been deleted.", http.StatusNotFound)
	case res.Status == http.StatusForbidden:
		res = unavailable("The user in the embed token can't see this.", http.StatusForbidden)
	}

	return res.
		WithHeader("Content-Security-Policy", actions.EmbedFrameAncestors(visit.Session.App)).
		WithHeader("Referrer-Policy", "no-referrer").
		WithHeader("Cache-Control", "no-store")
}

func unavailable(message string, status int) *web.Response {
	return inertia.Render("Embed/Unavailable", inertia.Props{"message": message}).
		WithStatus(status).
		WithHeader("Cache-Control", "no-store")
}

func startVisit(r *web.Request) (*EmbedVisit, error) {
	if id := r.Header.Get(EmbedSessionHeader); id != "" {
		session, err := actions.ResumeEmbedSession(r, id)

		return &EmbedVisit{Session: session, SessionID: id}, err
	}

	token := r.URL.Query().Get("token")
	if token == "" {
		return nil, actions.ErrEmbedNoToken
	}
	session, id, err := actions.StartEmbedSession(r, token)
	if err != nil {
		return nil, err
	}

	// The page's URL goes into the frame's history, so it leaves out the token.
	query := r.URL.Query()
	query.Del("token")
	r.URL.RawQuery = query.Encode()
	r.RequestURI = r.URL.RequestURI()

	return &EmbedVisit{Session: session, SessionID: id}, nil
}

// Embedded is the session the Embed middleware let in.
func Embedded(r *web.Request) *EmbedVisit {
	return r.Context().Value(embedKey{}).(*EmbedVisit)
}
