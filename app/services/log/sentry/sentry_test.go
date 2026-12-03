package sentry

import (
	"context"
	"strings"
	"testing"

	"github.com/getfider/fider/app/models/cmd"
	"github.com/getfider/fider/app/models/dto"
	. "github.com/getfider/fider/app/pkg/assert"
	"github.com/getfider/fider/app/pkg/errors"
	"github.com/getfider/fider/app/pkg/log"
)

func TestScrub(t *testing.T) {
	RegisterT(t)
	Expect(Scrub("mail to jon.snow+x@hcmdesign.com failed")).Equals("mail to [email] failed")
	Expect(Scrub("GET /signin/verify?k=abc123&x=1")).Equals("GET /signin/verify?k=[redacted]&x=1")
	Expect(Scrub("POST /oauth2/token code=xyz refresh_token=r1")).Equals("POST /oauth2/token code=[redacted] refresh_token=[redacted]")
	Expect(Scrub("Authorization: Bearer eyJ.a-b_c")).Equals("Authorization: Bearer [redacted]")
	Expect(Scrub(`body {"access_token":"t0k","email":"a%40b.com"}`)).Equals(`body {"access_token":"[redacted]","email":"[email]"}`)
	Expect(Scrub("lookup by API Key 'abc' failed")).Equals(`lookup by API Key "[redacted]" failed`)
	Expect(Scrub("401 from provider for sk-proj-abcdefghijklmnop1234")).Equals("401 from provider for [redacted]")
	Expect(Scrub("nothing personal here")).Equals("nothing personal here")
}

func TestNewEvent_Error(t *testing.T) {
	RegisterT(t)
	ctx := log.WithProperties(context.Background(), dto.Props{
		log.PropertyKeyTag:       "WEB",
		log.PropertyKeyUserID:    7,
		log.PropertyKeySessionID: "secret-session",
	})
	root := errors.New("send to bob@example.com failed")
	ev := newEvent(ctx, &cmd.LogError{Err: errors.Wrap(root, "failed to notify")})

	Expect(strings.HasPrefix(ev.Message, "send to [email] failed")).IsTrue() // title = root cause
	Expect(ev.Message).ContainsSubstring("failed to notify")
	Expect(ev.Message).ContainsSubstring("[email]")
	Expect(strings.Contains(ev.Message, "bob@example.com")).IsFalse()
	Expect(ev.Fingerprint).HasLen(1)
	Expect(strings.Contains(ev.Fingerprint[0], "failed to notify")).IsFalse() // grouped by root cause
	Expect(ev.Tags["Tag"]).Equals("WEB")
	Expect(ev.Tags["UserID"]).Equals("7")
	_, hasSession := ev.Tags["SessionID"]
	Expect(hasSession).IsFalse()
}

func TestNewEvent_MessageAndEmpty(t *testing.T) {
	RegisterT(t)
	ev := newEvent(context.Background(), &cmd.LogError{Message: "Webhook @{WebhookID} failed", Props: dto.Props{"WebhookID": 3}})
	Expect(ev.Message).Equals("Webhook @{WebhookID} failed")
	Expect(newEvent(context.Background(), &cmd.LogError{})).IsNil()
}
