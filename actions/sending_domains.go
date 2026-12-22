package actions

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

const dmarcRecord = `"v=DMARC1; p=none;"`

// AddSendingDomain registers the domain with SES using Easy DKIM and a bounce subdomain for MAIL FROM.
func AddSendingDomain(ctx context.Context, domain string) (models.SendingDomain, error) {
	ses := services.From(ctx).SES

	var tokens []string
	created, err := ses.CreateEmailIdentity(ctx, &sesv2.CreateEmailIdentityInput{
		EmailIdentity: aws.String(domain),
		DkimSigningAttributes: &types.DkimSigningAttributes{
			NextSigningKeyLength: types.DkimSigningKeyLengthRsa2048Bit,
		},
	})
	var exists *types.AlreadyExistsException
	switch {
	case errors.As(err, &exists):
		identity, err := ses.GetEmailIdentity(ctx, &sesv2.GetEmailIdentityInput{EmailIdentity: aws.String(domain)})
		if err != nil {
			return models.SendingDomain{}, err
		}
		tokens = identity.DkimAttributes.Tokens
	case err != nil:
		return models.SendingDomain{}, err
	default:
		tokens = created.DkimAttributes.Tokens
	}

	_, err = ses.PutEmailIdentityMailFromAttributes(ctx, &sesv2.PutEmailIdentityMailFromAttributesInput{
		EmailIdentity:       aws.String(domain),
		MailFromDomain:      aws.String("bounce." + domain),
		BehaviorOnMxFailure: types.BehaviorOnMxFailureUseDefaultValue,
	})
	if err != nil {
		return models.SendingDomain{}, err
	}

	region := ses.Options().Region
	records := []models.DNSRecord{}
	for _, token := range tokens {
		records = append(records, models.DNSRecord{
			Purpose: "dkim",
			Type:    "CNAME",
			Name:    token + "._domainkey." + domain,
			Value:   token + ".dkim.amazonses.com",
		})
	}
	records = append(records,
		models.DNSRecord{Purpose: "mail_from", Type: "MX", Name: "bounce." + domain, Value: fmt.Sprintf("10 feedback-smtp.%s.amazonses.com", region)},
		models.DNSRecord{Purpose: "spf", Type: "TXT", Name: "bounce." + domain, Value: `"v=spf1 include:amazonses.com ~all"`},
		models.DNSRecord{Purpose: "dmarc", Type: "TXT", Name: "_dmarc." + domain, Value: dmarcRecord},
	)
	for i := range records {
		records[i].Status = models.DomainPending
	}

	sending := models.SendingDomain{Domain: domain, Status: models.DomainPending, Records: db.NewJSON(records)}
	if err := model.Create(ctx, &sending); err != nil {
		return sending, err
	}

	return sending, CheckSendingDomain(ctx, &sending)
}

// CheckSendingDomain asks SES whether DKIM and MAIL FROM are verified and looks up the DMARC record.
// The domain can send once DKIM and MAIL FROM are verified.
func CheckSendingDomain(ctx context.Context, sending *models.SendingDomain) error {
	identity, err := services.From(ctx).SES.GetEmailIdentity(ctx, &sesv2.GetEmailIdentityInput{
		EmailIdentity: aws.String(sending.Domain),
	})
	if err != nil {
		return err
	}

	dkim := identityStatus(string(identity.DkimAttributes.Status))
	mailFrom := models.DomainPending
	if identity.MailFromAttributes != nil {
		mailFrom = identityStatus(string(identity.MailFromAttributes.MailFromDomainStatus))
	}
	dmarc, found, err := dmarcStatus(ctx, sending.Domain)
	if err != nil {
		return err
	}

	records := slices.Clone(sending.Records.V)
	for i, record := range records {
		records[i].Found = nil
		switch record.Purpose {
		case "dkim":
			records[i].Status = dkim
		case "mail_from", "spf":
			records[i].Status = mailFrom
		case "dmarc":
			records[i].Status = dmarc
			records[i].Found = found
		}
	}

	status := models.DomainPending
	switch {
	case dkim == models.DomainVerified && mailFrom == models.DomainVerified:
		status = models.DomainVerified
	case dkim == models.DomainFailed || mailFrom == models.DomainFailed:
		status = models.DomainFailed
	}

	now := date.Now(ctx)
	values := db.Values{"status": string(status), "records": db.NewJSON(records), "checked_at": now}
	if status == models.DomainVerified && sending.VerifiedAt == nil {
		values["verified_at"] = now
	}

	return model.Update(ctx, sending, values)
}

// CheckSendingDomains rechecks every domain, so DNS changes show up without anyone pressing Check now.
func CheckSendingDomains(ctx context.Context) error {
	domains, err := model.Query[models.SendingDomain]().Get(ctx)
	if err != nil {
		return err
	}

	var errs []error
	for _, domain := range domains {
		if err := CheckSendingDomain(ctx, &domain); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", domain.Domain, err))
		}
	}

	return errors.Join(errs...)
}

// RemoveSendingDomain deletes the SES identity and the domain.
func BroadcastsSentFrom(ctx context.Context, domain string) (int, error) {
	return db.Table("broadcasts").WhereEq("from_domain", domain).WhereNotNull("started_at").Count(ctx)
}

// SendingDomainInUse says why the domain has to stay, or is empty when it can be removed.
func SendingDomainInUse(ctx context.Context, domain string) (string, error) {
	sent, err := BroadcastsSentFrom(ctx, domain)
	if err != nil {
		return "", err
	}
	if sent > 0 {
		return "Domains that have sent broadcasts can't be removed.", nil
	}
	drips, err := db.Table("drip_campaigns").
		WhereEq("from_domain", domain).
		WhereIn("status", []models.DripStatus{models.DripRunning, models.DripPaused}).
		OrderBy("id").
		Pluck[string](ctx, "name")
	if err != nil || len(drips) == 0 {
		return "", err
	}

	return drips[0] + " sends from it. Change its from address first.", nil
}

func RemoveSendingDomain(ctx context.Context, sending *models.SendingDomain) error {
	_, err := services.From(ctx).SES.DeleteEmailIdentity(ctx, &sesv2.DeleteEmailIdentityInput{
		EmailIdentity: aws.String(sending.Domain),
	})
	var missing *types.NotFoundException
	if err != nil && !errors.As(err, &missing) {
		return err
	}

	return model.Delete(ctx, sending)
}

func identityStatus(status string) models.DomainStatus {
	switch status {
	case "SUCCESS":
		return models.DomainVerified
	case "FAILED", "TEMPORARY_FAILURE":
		return models.DomainFailed
	default:
		return models.DomainPending
	}
}

// dmarcStatus treats any DMARC policy as verified. found holds what was there when it isn't a DMARC record.
func dmarcStatus(ctx context.Context, domain string) (models.DomainStatus, *string, error) {
	values, err := services.From(ctx).LookupTXT(ctx, "_dmarc."+domain)
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
		return models.DomainPending, nil, nil
	}
	if err != nil {
		return "", nil, err
	}

	for _, value := range values {
		if strings.HasPrefix(value, "v=DMARC1") {
			return models.DomainVerified, nil, nil
		}
	}
	if len(values) == 0 {
		return models.DomainPending, nil, nil
	}

	found := strings.Join(values, " ")

	return models.DomainFailed, &found, nil
}
