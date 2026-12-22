package actions

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/slack"

	"app/models"
)

// SlackReady reports whether .env has the bot token and signing secret from the install's Slack app.
func SlackReady(ctx context.Context) bool {
	cfg := config.From(ctx).Slack

	return cfg.BotToken != "" && cfg.SigningSecret != ""
}

// SlackError is Slack refusing a Web API call, such as invalid_auth or missing_scope.
type SlackError struct {
	Method string
	Code   string
}

func (e *SlackError) Error() string {
	return fmt.Sprintf("Slack refused %s: %s", e.Method, e.Code)
}

// callSlack posts a form to a Slack Web API method with the bot token and decodes the answer into out.
func callSlack(ctx context.Context, method string, params url.Values, out any) error {
	res, err := httpclient.Token(config.From(ctx).Slack.BotToken).Form(params).Post(ctx, "https://slack.com/api/"+method)
	if err != nil {
		return err
	}
	if err := res.EnsureSuccessful(); err != nil {
		return err
	}

	var answer struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(res.Body, &answer); err != nil {
		return err
	}
	if !answer.OK {
		return &SlackError{Method: method, Code: answer.Error}
	}

	return json.Unmarshal(res.Body, out)
}

type slackPage struct {
	Metadata struct {
		NextCursor string `json:"next_cursor"`
	} `json:"response_metadata"`
}

type SlackWorkspace struct {
	Name   string `json:"name"`
	Domain string `json:"domain"`
	AppID  string `json:"app_id"`
	BotID  string `json:"bot_user_id"`
}

// CurrentSlackWorkspace asks Slack which workspace the bot token belongs to.
func CurrentSlackWorkspace(ctx context.Context) (SlackWorkspace, error) {
	var auth struct {
		Team   string `json:"team"`
		URL    string `json:"url"`
		UserID string `json:"user_id"`
		BotID  string `json:"bot_id"`
	}
	if err := callSlack(ctx, "auth.test", url.Values{}, &auth); err != nil {
		return SlackWorkspace{}, err
	}
	var bot struct {
		Bot struct {
			AppID string `json:"app_id"`
		} `json:"bot"`
	}
	if err := callSlack(ctx, "bots.info", url.Values{"bot": {auth.BotID}}, &bot); err != nil {
		return SlackWorkspace{}, err
	}
	domain := strings.TrimSuffix(strings.TrimPrefix(auth.URL, "https://"), "/")

	return SlackWorkspace{Name: auth.Team, Domain: domain, AppID: bot.Bot.AppID, BotID: auth.UserID}, nil
}

type SlackChannel struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Private bool   `json:"private"`
}

// SlackChannels lists the public channels and the private channels the bot was invited to.
func SlackChannels(ctx context.Context) ([]SlackChannel, error) {
	channels := []SlackChannel{}
	cursor := ""
	for {
		var page struct {
			slackPage
			Channels []struct {
				ID        string `json:"id"`
				Name      string `json:"name"`
				IsPrivate bool   `json:"is_private"`
			} `json:"channels"`
		}
		params := url.Values{"types": {"public_channel,private_channel"}, "exclude_archived": {"true"}, "limit": {"200"}}
		if cursor != "" {
			params.Set("cursor", cursor)
		}
		if err := callSlack(ctx, "conversations.list", params, &page); err != nil {
			return nil, err
		}
		for _, channel := range page.Channels {
			channels = append(channels, SlackChannel{ID: channel.ID, Name: channel.Name, Private: channel.IsPrivate})
		}
		if cursor = page.Metadata.NextCursor; cursor == "" {
			break
		}
	}
	slices.SortFunc(channels, func(a, b SlackChannel) int { return strings.Compare(a.Name, b.Name) })

	return channels, nil
}

type slackMember struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Deleted bool   `json:"deleted"`
	IsBot   bool   `json:"is_bot"`
	Profile struct {
		RealName string `json:"real_name"`
		Email    string `json:"email"`
	} `json:"profile"`
}

func (m slackMember) person() bool {
	return !m.Deleted && !m.IsBot && m.ID != "USLACKBOT"
}

// RefreshSlackUsers copies the workspace's people from Slack and matches each to the Waystation user with the same email.
func RefreshSlackUsers(ctx context.Context) error {
	members := []slackMember{}
	cursor := ""
	for {
		var page struct {
			slackPage
			Members []slackMember `json:"members"`
		}
		params := url.Values{"limit": {"200"}}
		if cursor != "" {
			params.Set("cursor", cursor)
		}
		if err := callSlack(ctx, "users.list", params, &page); err != nil {
			return err
		}
		members = append(members, page.Members...)
		if cursor = page.Metadata.NextCursor; cursor == "" {
			break
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		seen := []string{}
		for _, member := range members {
			if !member.person() {
				continue
			}
			if _, err := saveSlackUser(ctx, member); err != nil {
				return err
			}
			seen = append(seen, member.ID)
		}
		query := db.Table("slack_users")
		if len(seen) > 0 {
			query = query.WhereNotIn("slack_id", seen)
		}
		_, err := query.Delete(ctx)

		return err
	})
}

func saveSlackUser(ctx context.Context, member slackMember) (models.SlackUser, error) {
	person := models.SlackUser{SlackID: member.ID, Name: member.Profile.RealName, Handle: member.Name}
	if person.Name == "" {
		person.Name = member.Name
	}
	if member.Profile.Email != "" {
		person.Email = &member.Profile.Email
		user, err := model.Query[models.User]().WhereEq("email", strings.ToLower(member.Profile.Email)).First(ctx)
		if err == nil {
			person.UserID = &user.ID
		} else if !db.IsNotFound(err) {
			return person, err
		}
	}

	existing, err := model.Query[models.SlackUser]().WhereEq("slack_id", member.ID).First(ctx)
	if db.IsNotFound(err) {
		return person, model.Create(ctx, &person)
	}
	if err != nil {
		return person, err
	}
	err = model.Update(ctx, &existing, db.Values{"name": person.Name, "handle": person.Handle, "email": person.Email, "user_id": person.UserID})

	return existing, err
}

// SlackUserFor is the active Waystation user behind a Slack user, or nil when their Slack email matches nobody.
// People who joined Slack since the last refresh are looked up on the spot.
func SlackUserFor(ctx context.Context, slackID string) (*models.User, error) {
	person, err := model.Query[models.SlackUser]().WhereEq("slack_id", slackID).First(ctx)
	if db.IsNotFound(err) {
		var info struct {
			User slackMember `json:"user"`
		}
		if err := callSlack(ctx, "users.info", url.Values{"user": {slackID}}, &info); err != nil {
			return nil, err
		}
		if !info.User.person() {
			return nil, nil
		}
		person, err = saveSlackUser(ctx, info.User)
	}
	if err != nil || person.UserID == nil {
		return nil, err
	}

	user, err := model.Query[models.User]().WhereEq("status", models.Active).Find(ctx, *person.UserID)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &user, err
}

// slackName mentions the user when they're matched to someone in Slack, and names them otherwise.
func slackName(ctx context.Context, user *models.User) (slack.Markdown, error) {
	slackID, err := db.Table("slack_users").WhereEq("user_id", user.ID).OrderBy("id").Value[string](ctx, "slack_id")
	if db.IsNotFound(err) {
		return slack.Escape(user.Name), nil
	}
	if err != nil {
		return "", err
	}

	return slack.Mention(slackID), nil
}

// VerifySlackRequest checks Slack's v0 signature on a request it sent, such as a slash command.
func VerifySlackRequest(ctx context.Context, header http.Header, body []byte) bool {
	secret := config.From(ctx).Slack.SigningSecret
	if secret == "" {
		return false
	}
	timestamp := header.Get("X-Slack-Request-Timestamp")
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || date.Now(ctx).Sub(time.Unix(seconds, 0)).Abs() > 5*time.Minute {
		return false
	}
	signature, ok := strings.CutPrefix(header.Get("X-Slack-Signature"), "v0=")
	sent, err := hex.DecodeString(signature)
	if !ok || err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("v0:" + timestamp + ":"))
	mac.Write(body)

	return hmac.Equal(sent, mac.Sum(nil))
}
