package feature_test

import (
	"bytes"
	"mime/multipart"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

// saveBrand sends the branding form the way the page does: a multipart PUT.
func saveBrand(t *testing.T, client *laraveltest.Client, fields url.Values, files ...webtest.File) *webtest.Response {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, values := range fields {
		for _, value := range values {
			if err := form.WriteField(name, value); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, file := range files {
		part, err := form.CreateFormFile(file.Field, file.Name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(file.Content); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}

	return client.From("/settings/branding").PutBody("/settings/branding", form.FormDataContentType(), body.Bytes())
}

func currentSettings(t *testing.T, client *laraveltest.Client) *models.Settings {
	t.Helper()
	settings, err := models.CurrentSettings(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return settings
}

func TestAdminsSetTheBrandColorAndLogos(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin)

	saveBrand(t, as, url.Values{"color": {"#2563EB"}},
		webtest.FakeImage("logo", "logo.png", 200, 64),
		webtest.FakeImage("logo_dark", "logo-dark.png", 200, 64),
	).AssertFlash("toast.title", "Branding saved")

	settings := currentSettings(t, client)
	if settings.BrandColor == nil || *settings.BrandColor != "#2563eb" || settings.BrandLogo == nil || settings.BrandLogoDark == nil {
		t.Fatalf("brand color %v, logo %v, dark logo %v", settings.BrandColor, settings.BrandLogo, settings.BrandLogoDark)
	}

	page := as.Get("/contacts").AssertOK().AssertProp("brand.color", "#2563eb")
	logoURL := page.Prop[string]("brand.logo_url")
	if !strings.Contains(logoURL, "/brand/logo?v=") || !strings.Contains(page.Prop[string]("brand.logo_dark_url"), "/brand/logo-dark?v=") {
		t.Errorf("logo links %q and %q", logoURL, page.Prop[string]("brand.logo_dark_url"))
	}

	client.Get("/brand/logo").AssertOK().AssertHeader("Content-Type", "image/png")
	client.Get("/brand/logo-dark").AssertOK()
	client.Get("/brand/other").AssertNotFound()
}

func TestReplacingAndRemovingLogosDeletesTheOldFiles(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin)
	ctx := client.Context()

	saveBrand(t, as, url.Values{}, webtest.FakeImage("logo", "logo.png", 200, 64))
	first := *currentSettings(t, client).BrandLogo

	saveBrand(t, as, url.Values{}, webtest.FakeImage("logo", "logo.png", 300, 64))
	second := *currentSettings(t, client).BrandLogo
	if exists, err := storage.Exists(ctx, first); err != nil || exists {
		t.Errorf("first logo still stored: %v %v", exists, err)
	}

	saveBrand(t, as, url.Values{"remove_logo": {"1"}})
	if settings := currentSettings(t, client); settings.BrandLogo != nil || settings.BrandColor != nil {
		t.Errorf("logo %v, color %v after removing", settings.BrandLogo, settings.BrandColor)
	}
	if exists, err := storage.Exists(ctx, second); err != nil || exists {
		t.Errorf("second logo still stored: %v %v", exists, err)
	}
	client.Get("/brand/logo").AssertNotFound()
}

func TestTheBrandOnlyTakesPNGLogosAndHexColors(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	manager := client.Create(factories.User)
	svg := webtest.File{Field: "logo", Name: "logo.svg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)}

	saveBrand(t, client.ActingAs(&admin), url.Values{"color": {"blue"}}, svg).
		AssertInvalidMessage("color", "Enter a hex color like #1f5c45.").
		AssertInvalidMessage("logo", "Upload a PNG.")
	if settings := currentSettings(t, client); settings.BrandLogo != nil || settings.BrandColor != nil {
		t.Errorf("saved logo %v, color %v", settings.BrandLogo, settings.BrandColor)
	}

	client.ActingAs(&manager).Get("/settings/branding").AssertForbidden()
	saveBrand(t, client.ActingAs(&manager), url.Values{"color": {"#2563eb"}}).AssertForbidden()
}

func TestEmailsUseTheBrand(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	ctx := client.Context()
	invite := mails.Invite{Organization: "Northwind", InvitedBy: "Ana", Role: models.Admin, URL: "https://example.com/invite"}

	plain, err := mail.Render(ctx, invite)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain.HTML, "/brand/logo") || !strings.Contains(plain.HTML, "#09090b") {
		t.Error("an unbranded invite should use the default header and button")
	}

	saveBrand(t, client.ActingAs(&admin), url.Values{"color": {"#e11d48"}}, webtest.FakeImage("logo", "logo.png", 200, 64))

	branded, err := mail.Render(ctx, invite)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(branded.HTML, "/brand/logo?v=") || !strings.Contains(branded.HTML, "background-color: #e11d48") {
		t.Errorf("invite missing the brand logo or color:\n%s", branded.HTML)
	}

	contacts := client.CreateMany(1, factories.Contact)
	broadcast, recipients := startedBroadcast(t, client, contacts)
	html := `<html><body><img src="{{brand.logo_url}}"><p style="color: {{brand.color}}">Hi</p></body></html>`
	text := "Hi"
	broadcast.HTML, broadcast.Text = &html, &text
	message, err := actions.BroadcastMessage(ctx, &broadcast, &recipients[0], time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(message.HTML, "/brand/logo?v=") || !strings.Contains(message.HTML, "color: #e11d48") {
		t.Errorf("broadcast merge tags not filled:\n%s", message.HTML)
	}

	fields, err := actions.MergeFields(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, field := range fields {
		if field.Group == "Brand" && (field.Key == "brand.color" && field.Sample == "#e11d48" || field.Key == "brand.logo_url" && strings.Contains(field.Sample, "/brand/logo")) {
			found++
		}
	}
	if found != 2 {
		t.Errorf("brand merge fields missing: %+v", fields)
	}
}
