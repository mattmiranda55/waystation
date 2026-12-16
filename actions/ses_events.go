package actions

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// SNSMessage is the envelope Amazon SNS posts to the SES events webhook.
type SNSMessage struct {
	Type             string
	MessageId        string
	Token            string
	TopicArn         string
	Subject          string
	Message          string
	SubscribeURL     string
	Timestamp        string
	SignatureVersion string
	Signature        string
	SigningCertURL   string
}

var ErrUntrustedSNS = errors.New("the SNS message isn't signed by Amazon SNS for the configured topic")

var snsHost = regexp.MustCompile(`^sns\.[a-z0-9-]+\.amazonaws\.com(\.cn)?$`)

// VerifySNS checks the message comes from the configured topic and carries a valid SHA-256 SNS signature.
// SignatureVersion 1 uses SHA-1, so the topic must be set to SignatureVersion 2.
func VerifySNS(ctx context.Context, message *SNSMessage) error {
	topic := services.From(ctx).SESTopicARN
	if topic == "" || message.TopicArn != topic || message.SignatureVersion != "2" {
		return ErrUntrustedSNS
	}

	certURL, err := url.Parse(message.SigningCertURL)
	if err != nil || certURL.Scheme != "https" || !snsHost.MatchString(certURL.Host) || !strings.HasSuffix(certURL.Path, ".pem") {
		return ErrUntrustedSNS
	}

	certPEM, err := cache.Remember(ctx, "sns:cert:"+message.SigningCertURL, 24*time.Hour, func(ctx context.Context) (string, error) {
		return fetch(ctx, message.SigningCertURL)
	})
	if err != nil {
		return err
	}
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil {
		return ErrUntrustedSNS
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return err
	}
	key, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return ErrUntrustedSNS
	}

	signature, err := base64.StdEncoding.DecodeString(message.Signature)
	if err != nil {
		return ErrUntrustedSNS
	}
	digest := sha256.Sum256([]byte(snsStringToSign(message)))
	if rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature) != nil {
		return ErrUntrustedSNS
	}

	return nil
}

func snsStringToSign(message *SNSMessage) string {
	fields := [][2]string{{"Message", message.Message}, {"MessageId", message.MessageId}}
	if message.Type == "Notification" {
		if message.Subject != "" {
			fields = append(fields, [2]string{"Subject", message.Subject})
		}
		fields = append(fields, [2]string{"Timestamp", message.Timestamp}, [2]string{"TopicArn", message.TopicArn}, [2]string{"Type", message.Type})
	} else {
		fields = append(fields,
			[2]string{"SubscribeURL", message.SubscribeURL}, [2]string{"Timestamp", message.Timestamp},
			[2]string{"Token", message.Token}, [2]string{"TopicArn", message.TopicArn}, [2]string{"Type", message.Type},
		)
	}

	var builder strings.Builder
	for _, field := range fields {
		builder.WriteString(field[0] + "\n" + field[1] + "\n")
	}

	return builder.String()
}

// ConfirmSNSSubscription visits the subscribe URL so SNS starts sending events.
func ConfirmSNSSubscription(ctx context.Context, message *SNSMessage) error {
	subscribe, err := url.Parse(message.SubscribeURL)
	if err != nil || subscribe.Scheme != "https" || !snsHost.MatchString(subscribe.Host) {
		return ErrUntrustedSNS
	}

	_, err = fetch(ctx, message.SubscribeURL)

	return err
}

func fetch(ctx context.Context, address string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	response, err := services.From(ctx).HTTP.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s answered %s", address, response.Status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))

	return string(body), err
}

type sesEvent struct {
	EventType        string `json:"eventType"`
	NotificationType string `json:"notificationType"`
	Mail             struct {
		Tags map[string][]string `json:"tags"`
	} `json:"mail"`
	Bounce struct {
		BounceType        string `json:"bounceType"`
		BouncedRecipients []struct {
			EmailAddress   string `json:"emailAddress"`
			DiagnosticCode string `json:"diagnosticCode"`
		} `json:"bouncedRecipients"`
	} `json:"bounce"`
	Complaint struct {
		ComplaintFeedbackType string `json:"complaintFeedbackType"`
		ComplainedRecipients  []struct {
			EmailAddress string `json:"emailAddress"`
		} `json:"complainedRecipients"`
	} `json:"complaint"`
}

// HandleSESEvent records a delivery, bounce or complaint from SES. Hard bounces and complaints suppress the address.
func HandleSESEvent(ctx context.Context, body string) error {
	var event sesEvent
	if err := json.Unmarshal([]byte(body), &event); err != nil {
		return err
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		return err
	}

	var recipient *models.BroadcastRecipient
	var delivery *models.DripDelivery
	if tokens := event.Mail.Tags["waystation_recipient"]; len(tokens) > 0 {
		found, err := RecipientByToken(ctx, tokens[0])
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if err == nil {
			recipient = &found
		} else {
			found, err := DeliveryByToken(ctx, tokens[0])
			if err != nil && !db.IsNotFound(err) {
				return err
			}
			if err == nil {
				delivery = &found
			}
		}
	}
	var broadcastID, dripID *int64
	if recipient != nil {
		broadcastID = &recipient.BroadcastID
	}
	if delivery != nil {
		dripID = &delivery.DripCampaignID
	}
	update := func(ctx context.Context, values db.Values) error {
		if delivery != nil {
			return updateDelivery(ctx, delivery, values)
		}
		return updateRecipient(ctx, recipient, values)
	}

	kind := event.EventType
	if kind == "" {
		kind = event.NotificationType
	}
	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		switch kind {
		case "Delivery":
			return update(ctx, db.Values{"status": string(models.RecipientDelivered), "delivered_at": now})

		case "Bounce":
			for _, bounced := range event.Bounce.BouncedRecipients {
				detail := bounced.DiagnosticCode
				if event.Bounce.BounceType != "Permanent" {
					if err := update(ctx, db.Values{"status": string(models.RecipientSoftBounce), "detail": detail}); err != nil {
						return err
					}
					continue
				}
				if _, err := Suppress(ctx, NewSuppression{
					Email: bounced.EmailAddress, Reason: models.HardBounce, SourceType: models.DeliverySource,
					Detail: &detail, Payload: payload, BroadcastID: broadcastID, DripCampaignID: dripID,
				}); err != nil {
					return err
				}
				if err := update(ctx, db.Values{"status": string(models.RecipientBounced), "detail": detail}); err != nil {
					return err
				}
			}

		case "Complaint":
			detail := "Marked as spam"
			if event.Complaint.ComplaintFeedbackType != "" {
				detail = "Marked as spam (" + event.Complaint.ComplaintFeedbackType + ")"
			}
			for _, complained := range event.Complaint.ComplainedRecipients {
				if _, err := Suppress(ctx, NewSuppression{
					Email: complained.EmailAddress, Reason: models.Complaint, SourceType: models.DeliverySource,
					Detail: &detail, Payload: payload, BroadcastID: broadcastID, DripCampaignID: dripID,
				}); err != nil {
					return err
				}
			}
			return update(ctx, db.Values{"complained_at": now})
		}

		return nil
	})
}

func updateRecipient(ctx context.Context, recipient *models.BroadcastRecipient, values db.Values) error {
	if recipient == nil {
		return nil
	}

	switch recipient.Status {
	case models.RecipientSending, models.RecipientReview, models.RecipientUnknown:
		values["sent_at"] = recipient.WorkAt
		if _, ok := values["detail"]; !ok {
			values["detail"] = nil
		}
		if _, ok := values["status"]; !ok {
			values["status"] = string(models.RecipientSent)
		}
	}
	return model.Update(ctx, recipient, values)
}
