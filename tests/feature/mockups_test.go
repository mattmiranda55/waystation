package feature_test

import (
	"regexp"
	"testing"

	"app/routes"
	"app/tests"
)

func TestEveryMockupPageRenders(t *testing.T) {
	client := tests.New(t)
	param := regexp.MustCompile(`\{[a-z]+\}`)

	for uri, component := range routes.MockupPages {
		t.Run(component, func(t *testing.T) {
			client.Get(param.ReplaceAllString(uri, "1")).AssertOK().AssertInertia(component)
		})
	}
}
