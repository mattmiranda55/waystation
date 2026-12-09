package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// fakeSES answers the SES v2 identity calls and records each request.
type fakeSES struct {
	mu       sync.Mutex
	status   string
	requests []string
}

func (f *fakeSES) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)

	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodPost:
		fmt.Fprint(w, `{"IdentityType":"DOMAIN","DkimAttributes":{"Status":"PENDING","Tokens":["aaa","bbb","ccc"]}}`)
	case r.Method == http.MethodGet:
		fmt.Fprintf(w, `{"DkimAttributes":{"Status":%q,"Tokens":["aaa","bbb","ccc"]},
			"MailFromAttributes":{"MailFromDomain":"bounce.mail.example.com","MailFromDomainStatus":%q,"BehaviorOnMxFailure":"USE_DEFAULT_VALUE"}}`,
			f.status, f.status)
	default:
		fmt.Fprint(w, `{}`)
	}
}

func fakeSESFor(t *testing.T, client *laraveltest.Client) *fakeSES {
	fake := &fakeSES{status: "PENDING"}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)

	app := services.From(client.Context())
	app.SES = sesv2.New(sesv2.Options{
		Region:       "eu-west-1",
		BaseEndpoint: aws.String(server.URL),
		Credentials:  credentials.NewStaticCredentialsProvider("key", "secret", ""),
	})
	app.LookupTXT = func(_ context.Context, name string) ([]string, error) {
		return []string{"v=DMARC1; p=quarantine"}, nil
	}

	return fake
}

func TestAdminsAddAndVerifySendingDomains(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	fake := fakeSESFor(t, client)
	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin)

	as.Post("/settings/sending-domains", url.Values{"domain": {"not a domain"}}).
		AssertInvalidMessage("domain", "Enter a domain such as mail.example.com.")

	as.Post("/settings/sending-domains", url.Values{"domain": {"Mail.Example.com"}}).
		AssertRedirectContains("/settings/email-sending?domain=").
		AssertFlash("toast.title", "mail.example.com added")

	domain, err := model.Query[models.SendingDomain]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if domain.Status != models.DomainPending || len(domain.Records.V) != 6 {
		t.Fatalf("the domain is %s with %d records", domain.Status, len(domain.Records.V))
	}
	if record := domain.Records.V[3]; record.Value != "10 feedback-smtp.eu-west-1.amazonses.com" {
		t.Errorf("the MAIL FROM record is %+v", record)
	}

	as.Post("/settings/sending-domains", url.Values{"domain": {"mail.example.com"}}).
		AssertInvalidMessage("domain", "That domain is already added.")

	fake.status = "SUCCESS"
	path := "/settings/sending-domains/" + itoa(domain.ID)
	as.Post(path+"/check", nil).AssertFlash("toast.title", "mail.example.com is verified")
	as.Get("/settings/email-sending").
		AssertProp("domains.0.status", "verified").
		AssertProp("domains.0.records.5.status", "verified")

	as.Delete(path).AssertRedirect("/settings/email-sending")
	if got := strings.Join(fake.requests, ", "); got != "POST /v2/email/identities, PUT /v2/email/identities/mail.example.com/mail-from, "+
		"GET /v2/email/identities/mail.example.com, GET /v2/email/identities/mail.example.com, DELETE /v2/email/identities/mail.example.com" {
		t.Errorf("SES got %s", got)
	}

	member := client.Create(factories.User)
	client.ActingAs(&member).Post("/settings/sending-domains", url.Values{"domain": {"news.example.com"}}).AssertForbidden()
}
