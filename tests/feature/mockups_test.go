package feature_test

import (
	"regexp"
	"strings"
	"testing"

	"app/routes"
	"app/tests"
)

func TestEveryMockupPageRenders(t *testing.T) {
	client := tests.New(t)
	param := regexp.MustCompile(`\{[a-z]+\}`)

	for uri, page := range routes.MockupPages {
		component, _, _ := strings.Cut(page, ":")

		t.Run(page, func(t *testing.T) {
			client.Get(param.ReplaceAllString(uri, "1")).AssertOK().AssertInertia(component)
		})
	}
}

func TestEveryMockupMailRenders(t *testing.T) {
	client := tests.New(t)

	for uri := range routes.MockupMails {
		t.Run(uri, func(t *testing.T) {
			client.Get(uri).AssertOK().AssertSee("Sent by Waystation")
		})
	}

	client.Get("/mail/reset-password").AssertOK().AssertSee("Reset password").AssertSee("Sent by Waystation")
}

func TestExpiredSessionPageRenders(t *testing.T) {
	tests.New(t).Get("/errors/419").AssertOK().AssertViewIs("errors.419").AssertTitle("Your session expired · Waystation")
}
