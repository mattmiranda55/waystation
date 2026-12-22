package routes

import (
	"app/handlers/companyexports"
	"app/handlers/contactexports"
	"app/handlers/hubspotimports"
	"app/handlers/listexports"
	"app/handlers/recipientexports"
	"app/handlers/sendyconnections"
	"app/handlers/sendyimports"
	"app/handlers/suppressionexports"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	laravelmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/slack"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/handlers/accountpasswords"
	"app/handlers/analytics"
	"app/handlers/branding"
	"app/handlers/brandlogos"
	"app/handlers/broadcastduplicates"
	"app/handlers/broadcasts"
	"app/handlers/broadcastschedules"
	"app/handlers/broadcasttests"
	"app/handlers/businesshours"
	"app/handlers/clicks"
	"app/handlers/companies"
	"app/handlers/connectedapps"
	"app/handlers/contactnotes"
	"app/handlers/contactowners"
	"app/handlers/contacts"
	"app/handlers/csvimports"
	"app/handlers/dashboardcopies"
	"app/handlers/dashboardlayouts"
	"app/handlers/dashboards"
	"app/handlers/dashboardsharing"
	"app/handlers/dashboardwidgets"
	"app/handlers/deliveryreviews"
	"app/handlers/domainchecks"
	"app/handlers/driparchives"
	"app/handlers/dripcampaigns"
	"app/handlers/dripdeliveries"
	"app/handlers/dripemails"
	"app/handlers/dripenrollments"
	"app/handlers/driplocks"
	"app/handlers/drippauses"
	"app/handlers/dripstarts"
	"app/handlers/emailsending"
	"app/handlers/embedapps"
	"app/handlers/embedcompanies"
	"app/handlers/embedcontacts"
	"app/handlers/embeddashboards"
	"app/handlers/embedding"
	"app/handlers/embednotes"
	"app/handlers/embedsecrets"
	"app/handlers/embedwidgets"
	"app/handlers/enrollmentreassignments"
	"app/handlers/enrollments"
	"app/handlers/enrollmentsteps"
	"app/handlers/fields"
	"app/handlers/formembeds"
	"app/handlers/formexports"
	"app/handlers/formpauses"
	"app/handlers/forms"
	"app/handlers/importcancellations"
	"app/handlers/imports"
	"app/handlers/importskips"
	"app/handlers/incomingwebhooks"
	"app/handlers/inviteacceptances"
	"app/handlers/invites"
	"app/handlers/leadexports"
	"app/handlers/leadowners"
	"app/handlers/leadrouting"
	"app/handlers/leads"
	"app/handlers/leadsourcekeys"
	"app/handlers/leadsources"
	"app/handlers/leadstatuses"
	"app/handlers/listmembers"
	"app/handlers/lists"
	"app/handlers/mailboxes"
	"app/handlers/mailboxreminders"
	"app/handlers/microsoftconsents"
	"app/handlers/microsoftinvites"
	"app/handlers/mockups"
	"app/handlers/notificationreads"
	"app/handlers/notifications"
	"app/handlers/oauthauthorizations"
	"app/handlers/oauthclients"
	"app/handlers/oauthmetadata"
	"app/handlers/oauthrevocations"
	"app/handlers/oauthtokens"
	"app/handlers/opens"
	"app/handlers/passwords"
	"app/handlers/preferences"
	"app/handlers/preferencesuppressions"
	"app/handlers/publicforms"
	"app/handlers/routingrulepauses"
	"app/handlers/routingrules"
	"app/handlers/salestemplatecopies"
	"app/handlers/salestemplatepublications"
	"app/handlers/salestemplates"
	"app/handlers/salestemplateshares"
	"app/handlers/search"
	"app/handlers/segmentpreviews"
	"app/handlers/segments"
	"app/handlers/sendingdomains"
	"app/handlers/sequenceactivations"
	"app/handlers/sequenceduplicates"
	"app/handlers/sequenceexports"
	"app/handlers/sequencepauses"
	"app/handlers/sequences"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/setup"
	"app/handlers/signatures"
	"app/handlers/slackbuttons"
	"app/handlers/slackcommands"
	"app/handlers/slackpeople"
	"app/handlers/slackrulepauses"
	"app/handlers/slackrules"
	"app/handlers/slacksettings"
	"app/handlers/slacktests"
	"app/handlers/sociallogin"
	"app/handlers/subscriptiontypes"
	"app/handlers/suppressionremovals"
	"app/handlers/suppressions"
	"app/handlers/tags"
	"app/handlers/taskcompletions"
	"app/handlers/taskexports"
	"app/handlers/tasks"
	"app/handlers/templateduplicates"
	"app/handlers/templates"
	"app/handlers/templatetests"
	"app/handlers/tokens"
	"app/handlers/unsubscribes"
	"app/handlers/userdeactivations"
	"app/handlers/userpasswordresets"
	"app/handlers/userroles"
	"app/handlers/users"
	"app/handlers/webhookendpoints"
	"app/handlers/webhookretries"
	"app/handlers/webhooks"
	"app/handlers/webhooksecrets"
	"app/handlers/webhooksources"
	"app/handlers/webhooktests"
	"app/handlers/webversions"
	"app/middleware"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/o/{token}", opens.Show)
	route.Get("/c/{token}/{link}", clicks.Show)
	route.Get("/w/{token}", webversions.Show)
	route.Get("/brand/{logo}", brandlogos.Show)
	route.Get("/u/{token}", unsubscribes.Show)
	route.Post("/u/{token}", unsubscribes.Store).Without(laravelmiddleware.ValidateCSRFToken{})
	route.Get("/webhooks/incoming/{source}", incomingwebhooks.Show)
	route.Post("/webhooks/incoming/{source}", incomingwebhooks.Store).Without(laravelmiddleware.ValidateCSRFToken{})
	route.Get("/f/embed.js", formembeds.Show)
	route.Get("/f/{form}", publicforms.Show)
	route.Post("/slack/commands", slackcommands.Store).Without(laravelmiddleware.ValidateCSRFToken{})
	route.Handle("POST /slack/interactions", slack.Interactions{}).Without(laravelmiddleware.ValidateCSRFToken{})
	route.Middleware(laravelmiddleware.ThrottlePerMinute(30)).Post("/f/{form}", publicforms.Store).Without(laravelmiddleware.ValidateCSRFToken{})
	route.Prefix("/embed").Name("embed.").
		Without(laravelmiddleware.StartSession{}, auth.Session[models.User]{}, laravelmiddleware.ValidateCSRFToken{}).
		Middleware(middleware.Embed{}).
		Group(func(route *routing.Router) {
			route.Resource("contacts", routing.Resource{Index: embedcontacts.Index, Show: embedcontacts.Show})
			route.Prefix("/contacts/{contact}").Name("contacts.").Resource("notes", routing.Resource{Store: embednotes.Store})
			route.Resource("companies", routing.Resource{Index: embedcompanies.Index, Show: embedcompanies.Show})
			route.Resource("dashboards", routing.Resource{Show: embeddashboards.Show})
			route.Prefix("/dashboards/{dashboard}").Name("dashboards.").Resource("widgets", routing.Resource{Show: embedwidgets.Show})
		})
	route.Without(laravelmiddleware.StartSession{}, auth.Session[models.User]{}, laravelmiddleware.ValidateCSRFToken{}).
		Group(func(route *routing.Router) {
			route.Get("/.well-known/oauth-authorization-server", oauthmetadata.Server)
			route.Get("/.well-known/oauth-protected-resource", oauthmetadata.Resource)
			route.Get("/.well-known/oauth-protected-resource/{resource...}", oauthmetadata.Resource)
			route.Middleware(laravelmiddleware.ThrottlePerMinute(60)).Group(func(route *routing.Router) {
				route.Handle("POST /oauth/token", http.HandlerFunc(oauthtokens.Store))
				route.Handle("POST /oauth/revoke", http.HandlerFunc(oauthrevocations.Store))
			})
			route.Middleware(laravelmiddleware.ThrottlePerMinute(10)).Handle("POST /oauth/register", http.HandlerFunc(oauthclients.Store))
		})
	route.Get("/preferences/{token}", preferences.Show)
	route.Patch("/preferences/{token}", preferences.Update)
	route.Post("/preferences/{token}/suppression", preferencesuppressions.Store)
	route.Delete("/preferences/{token}/suppression", preferencesuppressions.Destroy)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/setup", setup.Show).Name("setup")
		route.Post("/setup", setup.Store)
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/forgot-password", passwords.ShowForgotPassword).Name("password.request")
		route.Post("/forgot-password", passwords.SendResetLink)
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword)
		route.Get("/invites/{token}", inviteacceptances.Show).Name("invites.accept")
		route.Post("/invites/{token}", inviteacceptances.Store)
		route.Get("/invites/{token}/microsoft", microsoftinvites.Show)
		route.Get("/auth/microsoft/redirect", sociallogin.Redirect)
	})

	// Microsoft returns here for sign-in and for signed-in people connecting a mailbox or granting consent.
	route.Get("/auth/microsoft/callback", sociallogin.Callback)

	route.Middleware(auth.Authenticate{}, middleware.TrackActivity{}).Group(func(route *routing.Router) {
		route.Get("/", func(*web.Request) *web.Response {
			return web.Redirect("/contacts")
		}).Name("home")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/oauth/authorize", oauthauthorizations.Show).Name("oauth.authorize")
		route.Post("/oauth/authorize", oauthauthorizations.Store)
		route.Delete("/oauth/authorize", oauthauthorizations.Destroy)

		route.Singleton("contact-owner", routing.Singleton{Update: contactowners.Update})
		route.Get("/contacts/export", contactexports.Show).Name("contacts.export")
		route.Resource("contacts", routing.Resource{
			Index:   contacts.Index,
			Store:   contacts.Store,
			Show:    contacts.Show,
			Update:  contacts.Update,
			Destroy: contacts.Destroy,
		})
		route.Prefix("/contacts/{contact}").Name("contacts.").Resource("notes", routing.Resource{
			Store:   contactnotes.Store,
			Update:  contactnotes.Update,
			Destroy: contactnotes.Destroy,
		})
		route.Get("/leads/export", leadexports.Show).Name("leads.export")
		route.Resource("leads", routing.Resource{Index: leads.Index})
		route.Singleton("lead-status", routing.Singleton{Update: leadstatuses.Update})
		route.Singleton("lead-owner", routing.Singleton{Update: leadowners.Update})
		route.Get("/forms/{form}/export", formexports.Show).Name("forms.export")
		route.Resource("forms", routing.Resource{Index: forms.Index, Show: forms.Show})
		route.Get("/tasks/export", taskexports.Show).Name("tasks.export")
		route.Resource("tasks", routing.Resource{Index: tasks.Index, Store: tasks.Store, Update: tasks.Update, Destroy: tasks.Destroy})
		route.Prefix("/tasks/{task}").Name("tasks.").Singleton("completion", routing.Singleton{
			Store:   taskcompletions.Store,
			Destroy: taskcompletions.Destroy,
		})

		route.Get("/companies/export", companyexports.Show).Name("companies.export")
		route.Resource("companies", routing.Resource{
			Index:   companies.Index,
			Store:   companies.Store,
			Show:    companies.Show,
			Update:  companies.Update,
			Destroy: companies.Destroy,
		})

		route.Get("/lists/{list}/export", listexports.Show).Name("lists.export")
		route.Resource("lists", routing.Resource{Index: lists.Index, Show: lists.Show})
		route.Get("/broadcasts/{broadcast}/export", recipientexports.Show).Name("broadcasts.export")
		route.Resource("broadcasts", routing.Resource{Index: broadcasts.Index, Show: broadcasts.Show})
		route.Resource("drip-campaigns", routing.Resource{Index: dripcampaigns.Index, Show: dripcampaigns.Show})
		route.Prefix("/drip-campaigns/{drip_campaign}").Name("drip-campaigns.").
			Resource("deliveries", routing.Resource{Show: dripdeliveries.Show})
		route.Resource("templates", routing.Resource{Index: templates.Index})
		route.Get("/preferences/preview", preferences.Preview)
		route.Get("/suppressions/export", suppressionexports.Show).Name("suppressions.export")
		route.Resource("suppressions", routing.Resource{Index: suppressions.Index, Show: suppressions.Show})

		route.Middleware(middleware.Marketing{}).Group(func(route *routing.Router) {
			route.Resource("lists", routing.Resource{Store: lists.Store, Update: lists.Update, Destroy: lists.Destroy})
			route.Resource("forms", routing.Resource{Store: forms.Store, Edit: forms.Edit, Update: forms.Update, Destroy: forms.Destroy})
			route.Prefix("/forms/{form}").Name("forms.").Singleton("pause", routing.Singleton{
				Store:   formpauses.Store,
				Destroy: formpauses.Destroy,
			})
			route.Prefix("/lists/{list}").Name("lists.").Singleton("members", routing.Singleton{
				Store:   listmembers.Store,
				Destroy: listmembers.Destroy,
			})
			route.Resource("segments", routing.Resource{
				Create: segments.Create,
				Store:  segments.Store,
				Edit:   segments.Edit,
				Update: segments.Update,
			})
			route.Singleton("segment-preview", routing.Singleton{Store: segmentpreviews.Store})

			route.Resource("broadcasts", routing.Resource{Store: broadcasts.Store, Edit: broadcasts.Edit, Update: broadcasts.Update, Destroy: broadcasts.Destroy})
			route.Prefix("/broadcasts/{broadcast}").Name("broadcasts.").Group(func(route *routing.Router) {
				route.Singleton("test", routing.Singleton{Store: broadcasttests.Store})
				route.Singleton("schedule", routing.Singleton{Store: broadcastschedules.Store, Destroy: broadcastschedules.Destroy})
				route.Singleton("duplicate", routing.Singleton{Store: broadcastduplicates.Store})
				route.Post("/recipients/{recipient}/review", deliveryreviews.Store).Name("recipients.review")
			})

			route.Resource("drip-campaigns", routing.Resource{
				Store:   dripcampaigns.Store,
				Edit:    dripcampaigns.Edit,
				Update:  dripcampaigns.Update,
				Destroy: dripcampaigns.Destroy,
			})
			route.Prefix("/drip-campaigns/{drip_campaign}").Name("drip-campaigns.").Group(func(route *routing.Router) {
				route.Resource("emails", routing.Resource{Store: dripemails.Store, Update: dripemails.Update, Destroy: dripemails.Destroy})
				route.Singleton("start", routing.Singleton{Store: dripstarts.Store})
				route.Singleton("pause", routing.Singleton{Store: drippauses.Store, Destroy: drippauses.Destroy})
				route.Singleton("lock", routing.Singleton{Store: driplocks.Store, Destroy: driplocks.Destroy})
				route.Singleton("archive", routing.Singleton{Store: driparchives.Store})
				route.Resource("enrollments", routing.Resource{Destroy: dripenrollments.Destroy})
			})

			route.Resource("templates", routing.Resource{
				Create:  templates.Create,
				Store:   templates.Store,
				Edit:    templates.Edit,
				Update:  templates.Update,
				Destroy: templates.Destroy,
			})
			route.Prefix("/templates/{template}").Name("templates.").Singleton("duplicate", routing.Singleton{
				Store: templateduplicates.Store,
			})
			route.Singleton("template-test", routing.Singleton{Store: templatetests.Store})

			route.Resource("suppressions", routing.Resource{Store: suppressions.Store, Destroy: suppressions.Destroy})
			route.Singleton("suppression-removal", routing.Singleton{Store: suppressionremovals.Store})
		})

		route.Resource("sales-templates", routing.Resource{
			Index:   salestemplates.Index,
			Store:   salestemplates.Store,
			Show:    salestemplates.Show,
			Edit:    salestemplates.Edit,
			Update:  salestemplates.Update,
			Destroy: salestemplates.Destroy,
		})
		route.Prefix("/sales-templates/{sales_template}").Name("sales-templates.").Group(func(route *routing.Router) {
			route.Singleton("publication", routing.Singleton{Store: salestemplatepublications.Store})
			route.Singleton("share", routing.Singleton{Store: salestemplateshares.Store})
			route.Singleton("copy", routing.Singleton{Store: salestemplatecopies.Store})
		})

		route.Get("/analytics", analytics.Index).Name("analytics.index")
		route.Resource("dashboards", routing.Resource{
			Index:   dashboards.Index,
			Store:   dashboards.Store,
			Show:    dashboards.Show,
			Update:  dashboards.Update,
			Destroy: dashboards.Destroy,
		})
		route.Prefix("/dashboards/{dashboard}").Name("dashboards.").Group(func(route *routing.Router) {
			route.Singleton("layout", routing.Singleton{Update: dashboardlayouts.Update})
			route.Singleton("sharing", routing.Singleton{Update: dashboardsharing.Update})
			route.Resource("copies", routing.Resource{Store: dashboardcopies.Store})
			route.Resource("widgets", routing.Resource{Store: dashboardwidgets.Store})
		})

		route.Resource("sequences", routing.Resource{
			Index:   sequences.Index,
			Store:   sequences.Store,
			Show:    sequences.Show,
			Edit:    sequences.Edit,
			Update:  sequences.Update,
			Destroy: sequences.Destroy,
		})
		route.Get("/sequences/{sequence}/export", sequenceexports.Show).Name("sequences.export")
		route.Prefix("/sequences/{sequence}").Name("sequences.").Group(func(route *routing.Router) {
			route.Singleton("duplicate", routing.Singleton{Store: sequenceduplicates.Store})
			route.Singleton("activation", routing.Singleton{Store: sequenceactivations.Store})
			route.Singleton("pause", routing.Singleton{Store: sequencepauses.Store, Destroy: sequencepauses.Destroy})
			route.Resource("enrollments", routing.Resource{Store: enrollments.Store, Destroy: enrollments.Destroy})
			route.Prefix("/enrollments/{enrollment}").Name("enrollments.").
				Resource("steps", routing.Resource{Store: enrollmentsteps.Store, Destroy: enrollmentsteps.Destroy})
			route.Singleton("reassignment", routing.Singleton{Store: enrollmentreassignments.Store})
		})

		route.Get("/search", search.Index).Name("search")
		route.Resource("notifications", routing.Resource{Index: notifications.Index, Show: notifications.Show})
		route.Singleton("notification-reads", routing.Singleton{Store: notificationreads.Store})
		route.Singleton("account", routing.Singleton{Show: account.Show, Update: account.Update})
		route.Prefix("/account").Name("account.").Group(func(route *routing.Router) {
			route.Singleton("password", routing.Singleton{Update: accountpasswords.Update})
			route.Singleton("signature", routing.Singleton{Update: signatures.Update})
			route.Singleton("business-hours", routing.Singleton{Update: businesshours.Update})
			route.Singleton("mailbox", routing.Singleton{Store: mailboxes.Store, Destroy: mailboxes.Destroy})
			route.Resource("tokens", routing.Resource{Store: tokens.Store, Destroy: tokens.Destroy})
			route.Resource("connected-apps", routing.Resource{Destroy: connectedapps.Destroy})
		})

		route.Middleware(middleware.Admin{}).Group(func(route *routing.Router) {
			route.Singleton("settings", routing.Singleton{Show: settings.Show, Update: settings.Update})

			route.Prefix("/settings").Name("settings.").Group(func(route *routing.Router) {
				route.Singleton("microsoft-consent", routing.Singleton{Store: microsoftconsents.Store})
				route.Resource("users", routing.Resource{Index: users.Index, Update: users.Update})
				route.Prefix("/users/{user}").Name("users.").Group(func(route *routing.Router) {
					route.Singleton("role", routing.Singleton{Update: userroles.Update})
					route.Singleton("deactivation", routing.Singleton{
						Store:   userdeactivations.Store,
						Destroy: userdeactivations.Destroy,
					})
					route.Singleton("password-reset", routing.Singleton{Store: userpasswordresets.Store})
					route.Singleton("mailbox-reminder", routing.Singleton{Store: mailboxreminders.Store})
				})
				route.Resource("invites", routing.Resource{
					Store:   invites.Store,
					Update:  invites.Update,
					Destroy: invites.Destroy,
				})
				route.Resource("fields", routing.Resource{
					Index:   fields.Index,
					Store:   fields.Store,
					Update:  fields.Update,
					Destroy: fields.Destroy,
				})
				route.Resource("tags", routing.Resource{Update: tags.Update, Destroy: tags.Destroy})
				route.Singleton("email-sending", routing.Singleton{Show: emailsending.Show})
				route.Singleton("branding", routing.Singleton{Show: branding.Show, Update: branding.Update})
				route.Resource("sending-domains", routing.Resource{
					Store:   sendingdomains.Store,
					Destroy: sendingdomains.Destroy,
				})
				route.Prefix("/sending-domains/{sending_domain}").Name("sending-domains.").Singleton("check", routing.Singleton{
					Store: domainchecks.Store,
				})
				route.Resource("subscription-types", routing.Resource{
					Index:   subscriptiontypes.Index,
					Store:   subscriptiontypes.Store,
					Update:  subscriptiontypes.Update,
					Destroy: subscriptiontypes.Destroy,
				})
				route.Resource("imports", routing.Resource{Index: imports.Index, Show: imports.Show})
				// Imports have no size cap; files stream to storage and import in steps.
				route.Prefix("/imports").Name("imports.").Limits(web.Limits{Uploads: web.NoLimit}).Group(func(route *routing.Router) {
					route.Singleton("csv", routing.Singleton{Store: csvimports.Store})
					route.Singleton("hubspot", routing.Singleton{Store: hubspotimports.Store})
					route.Singleton("sendy", routing.Singleton{Store: sendyimports.Store})
					route.Prefix("/sendy").Name("sendy.").Group(func(route *routing.Router) {
						route.Singleton("connection", routing.Singleton{Store: sendyconnections.Store})
					})
					route.Prefix("/{import}").Group(func(route *routing.Router) {
						route.Singleton("cancellation", routing.Singleton{Store: importcancellations.Store})
						route.Get("/skipped.csv", importskips.Index).Name("skipped")
					})
				})
				route.Singleton("lead-routing", routing.Singleton{Show: leadrouting.Show, Update: leadrouting.Update})
				route.Prefix("/lead-routing").Name("lead-routing.").Group(func(route *routing.Router) {
					route.Resource("rules", routing.Resource{
						Store:   routingrules.Store,
						Update:  routingrules.Update,
						Destroy: routingrules.Destroy,
					})
					route.Prefix("/rules/{rule}").Name("rules.").Singleton("pause", routing.Singleton{
						Store:   routingrulepauses.Store,
						Destroy: routingrulepauses.Destroy,
					})
					route.Resource("sources", routing.Resource{Store: leadsources.Store, Update: leadsources.Update, Destroy: leadsources.Destroy})
					route.Prefix("/sources/{source}").Name("sources.").Singleton("key", routing.Singleton{
						Update: leadsourcekeys.Update,
					})
				})
				route.Singleton("slack", routing.Singleton{Show: slacksettings.Show})
				route.Prefix("/slack").Name("slack.").Group(func(route *routing.Router) {
					route.Resource("rules", routing.Resource{
						Store:   slackrules.Store,
						Update:  slackrules.Update,
						Destroy: slackrules.Destroy,
					})
					route.Prefix("/rules/{rule}").Name("rules.").Singleton("pause", routing.Singleton{
						Store:   slackrulepauses.Store,
						Destroy: slackrulepauses.Destroy,
					})
					route.Singleton("test", routing.Singleton{Store: slacktests.Store})
					route.Singleton("people", routing.Singleton{Store: slackpeople.Store})
					route.Singleton("buttons", routing.Singleton{Update: slackbuttons.Update})
				})
				route.Singleton("embedding", routing.Singleton{Show: embedding.Show})
				route.Prefix("/embedding").Name("embedding.").Group(func(route *routing.Router) {
					route.Resource("apps", routing.Resource{Store: embedapps.Store, Update: embedapps.Update, Destroy: embedapps.Destroy})
					route.Prefix("/apps/{app}").Name("apps.").Singleton("secret", routing.Singleton{Update: embedsecrets.Update})
				})
				route.Singleton("webhooks", routing.Singleton{Show: webhooks.Show})
				route.Prefix("/webhooks").Name("webhooks.").Group(func(route *routing.Router) {
					route.Resource("sources", routing.Resource{Store: webhooksources.Store, Update: webhooksources.Update, Destroy: webhooksources.Destroy})
					route.Resource("endpoints", routing.Resource{
						Store:   webhookendpoints.Store,
						Show:    webhookendpoints.Show,
						Update:  webhookendpoints.Update,
						Destroy: webhookendpoints.Destroy,
					})
					route.Prefix("/endpoints/{endpoint}").Name("endpoints.").Group(func(route *routing.Router) {
						route.Singleton("secret", routing.Singleton{Update: webhooksecrets.Update})
						route.Singleton("test", routing.Singleton{Store: webhooktests.Store})
					})
					route.Prefix("/deliveries/{delivery}").Name("deliveries.").Singleton("retry", routing.Singleton{
						Store: webhookretries.Store,
					})
				})
			})
		})
	})

	if cfg.App.Env == config.Local || cfg.App.Env == config.Testing {
		Mockups(route)
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// Mockups serves the design mockups with fake data. Each route goes away when its real handler lands.
func Mockups(route *routing.Router) {
	for uri, component := range MockupPages {
		route.Get(uri, mockups.Page(component))
	}

	// The real 419 page renders before Inertia runs, so it's an HTML view.
	route.Get("/errors/419", func(*web.Request) *web.Response {
		return web.View("errors.419", web.ErrorPage{Status: 419, Title: "Page Expired", Message: "Page Expired"})
	})

	for uri, name := range MockupMails {
		route.Get(uri, mockups.Mail(name))
	}

	route.Get("/mail/reset-password", mockups.ResetPasswordMail)
}

var MockupMails = map[string]string{
	"/mail/invite":               "invite",
	"/mail/mailbox-disconnected": "mailbox-disconnected",
	"/mail/import-finished":      "import-finished",
}

var MockupPages = map[string]string{
	"/errors/403": "Error:403",
	"/errors/404": "Error:404",
	"/errors/500": "Error:500",
	"/errors/503": "Error:503",
}
