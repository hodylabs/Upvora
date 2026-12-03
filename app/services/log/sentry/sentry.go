// Package sentry reports server errors to any Sentry-compatible tracker
// (Sentry, GlitchTip, Rustrak, Bugsink). It is off unless LOG_SENTRY_DSN is set.
package sentry

import (
	"context"
	"fmt"
	stdLog "log"
	"regexp"
	"time"

	sentrygo "github.com/getsentry/sentry-go"

	"github.com/getfider/fider/app/models/cmd"
	"github.com/getfider/fider/app/pkg/bus"
	"github.com/getfider/fider/app/pkg/env"
	"github.com/getfider/fider/app/pkg/errors"
	"github.com/getfider/fider/app/pkg/log"
)

func init() {
	bus.Register(Service{})
}

type Service struct{}

func (s Service) Name() string {
	return "Sentry"
}

func (s Service) Category() string {
	return "log"
}

func (s Service) Enabled() bool {
	return !env.IsTest() && env.Config.Log.SentryDSN != ""
}

func (s Service) Init() {
	err := sentrygo.Init(sentrygo.ClientOptions{
		Dsn:            env.Config.Log.SentryDSN,
		Environment:    env.Config.Log.SentryEnvironment,
		Release:        env.Version(),
		SendDefaultPII: false,
	})
	if err != nil {
		// A bad DSN must not stop the board from starting. err can echo the DSN, so it is not printed.
		stdLog.Print("sentry: error reporting disabled: LOG_SENTRY_DSN is not a valid DSN")
		return
	}
	bus.AddListener(logError)
}

// Flush waits up to two seconds for queued reports; call it on shutdown.
func Flush() {
	sentrygo.Flush(2 * time.Second)
}

func logError(ctx context.Context, c *cmd.LogError) {
	if ev := newEvent(ctx, c); ev != nil {
		sentrygo.CaptureEvent(ev)
	}
}

// propsSent are the only log properties forwarded; the rest may hold personal data.
var propsSent = []string{log.PropertyKeyTag, log.PropertyKeyTenantID, log.PropertyKeyUserID}

func newEvent(ctx context.Context, c *cmd.LogError) *sentrygo.Event {
	var text, group string
	if c.Err != nil {
		text, group = c.Err.Error(), errors.Cause(c.Err).Error()
	} else {
		// Errorf's message is the template, before props are filled in, so it holds no values.
		text, group = c.Message, c.Message
	}
	if text == "" {
		return nil
	}

	ev := sentrygo.NewEvent()
	ev.Level = sentrygo.LevelError
	ev.Message = Scrub(text)
	if group != text {
		// Trackers title an issue by the first line; lead with the root cause, not "Error Trace:".
		ev.Message = Scrub(group + "\n\n" + text)
	}
	// Group by the root cause, not the wrapping trace, so one bug is one issue.
	ev.Fingerprint = []string{Scrub(group)}
	props := log.GetProperties(ctx)
	for _, k := range propsSent {
		if v, ok := props[k]; ok && v != nil {
			ev.Tags[k] = fmt.Sprint(v)
		}
	}
	return ev
}

var (
	emailRe  = regexp.MustCompile(`(?i)[a-z0-9._%+-]+(?:@|%40)[a-z0-9.-]+\.[a-z]{2,}`)
	secretRe = regexp.MustCompile(`(?i)\b(k|key|code|token|state|access_token|refresh_token|id_token|password|secret|client_secret)=[^&\s"']+`)
	quotedRe = regexp.MustCompile(`(?i)("?\b(?:api[ _-]?key|key|token|access_token|refresh_token|id_token|password|secret|client_secret)"?\s*[:=]?\s*)("[^"]*"|'[^']*')`)
	bearerRe = regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9._~+/=-]+`)
	apiKeyRe = regexp.MustCompile(`\b(?:sk|pk|rk|xox[abpr])[-_][A-Za-z0-9_-]{16,}`)
)

// Scrub removes email addresses, sign-in keys and tokens. The tracker has no
// server-side scrubbing of its own, so nothing personal may leave here.
// shortcut: a blocklist, so secrets must also stay out of error text at the source.
func Scrub(s string) string {
	s = emailRe.ReplaceAllString(s, "[email]")
	s = secretRe.ReplaceAllString(s, "$1=[redacted]")
	s = quotedRe.ReplaceAllString(s, `$1"[redacted]"`)
	s = apiKeyRe.ReplaceAllString(s, "[redacted]")
	return bearerRe.ReplaceAllString(s, "Bearer [redacted]")
}
