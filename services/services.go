package services

import (
	"context"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"net"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/support/outbound"
)

type Services struct {
	App *laravel.App

	// PasswordSignIn lives in .env so an admin account can't turn off the only way back in.
	PasswordSignIn bool

	// SES manages sending domains. It reads the same AWS settings as the ses mailer.
	SES *sesv2.Client

	LookupTXT func(ctx context.Context, name string) ([]string, error)

	// SESTopicARN is the SNS topic SES publishes delivery, bounce and complaint events to. Messages from other topics are refused.
	SESTopicARN string

	// HTTP makes outbound requests, such as webhook deliveries and SNS certificate fetches.
	HTTP *http.Client

	// ClientMetadata fetches OAuth client metadata documents. It only reaches public addresses.
	ClientMetadata *http.Client

	// HubSpotURL is where HubSpot imports call the HubSpot API. Tests and local emulators point it elsewhere.
	HubSpotURL string

	// GraphURL is the Microsoft Graph API base, and MicrosoftLoginURL is where mailbox tokens are refreshed. Tests and local emulators point both elsewhere.
	GraphURL          string
	MicrosoftLoginURL string

	// OpenSendy opens a Sendy install's MySQL database for a Sendy import.
	OpenSendy func(url string) (*db.DB, error)
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		App:               app,
		PasswordSignIn:    env.Bool("PASSWORD_SIGN_IN", true),
		SES:               sesv2.NewFromConfig(awsConfig(env)),
		LookupTXT:         net.DefaultResolver.LookupTXT,
		SESTopicARN:       env.String("SES_SNS_TOPIC_ARN", ""),
		HTTP:              outbound.Client(),
		ClientMetadata:    outbound.PublicOnly(),
		HubSpotURL:        env.String("HUBSPOT_URL", "https://api.hubapi.com"),
		GraphURL:          env.String("MICROSOFT_GRAPH_URL", "https://graph.microsoft.com/v1.0"),
		MicrosoftLoginURL: env.String("MICROSOFT_LOGIN_URL", "https://login.microsoftonline.com"),
		OpenSendy: func(url string) (*db.DB, error) {
			return db.Open(db.Config{URL: url, MaxConnections: 2}, mysql.Driver)
		},
	}
}

func awsConfig(env *config.Env) aws.Config {
	options := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(env.Require("AWS_DEFAULT_REGION")),
		awsconfig.WithHTTPClient(outbound.Client()),
	}
	if key := env.String("AWS_ACCESS_KEY_ID", ""); key != "" {
		options = append(options, awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			key, env.String("AWS_SECRET_ACCESS_KEY", ""), env.String("AWS_SESSION_TOKEN", ""),
		)))
	}
	// The ses mailer reads the same variable, so one setting moves both to a local emulator.
	if endpoint := env.String("AWS_ENDPOINT_URL_SESV2", ""); endpoint != "" {
		options = append(options, awsconfig.WithBaseEndpoint(endpoint))
	}
	if profile := env.String("AWS_PROFILE", ""); profile != "" {
		options = append(options, awsconfig.WithSharedConfigProfile(profile))
	}

	cfg, err := awsconfig.LoadDefaultConfig(context.Background(), options...)
	if err != nil {
		panic(err)
	}

	return cfg
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
