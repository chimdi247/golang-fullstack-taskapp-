package mailer

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"strings"
	"time"
)

const layout = `<!doctype html>
<html><body style="margin:0;padding:24px;background:#f3f4f6;font-family:Arial,Helvetica,sans-serif;color:#1f2937">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0"><tr><td align="center">
<table role="presentation" width="520" cellspacing="0" cellpadding="0" style="background:#ffffff;border-radius:8px;padding:32px">
<tr><td>
<h2 style="margin:0 0 16px 0;color:#0b85f8">{{.Title}}</h2>
{{.Body}}
<p style="margin:32px 0 0 0;font-size:12px;color:#6b7280">{{.Footer}}</p>
</td></tr></table>
</td></tr></table></body></html>`

var layoutTmpl = template.Must(template.New("layout").Parse(layout))

func render(title, bodyHTML, footer string) (string, error) {
	var b bytes.Buffer
	err := layoutTmpl.Execute(&b, map[string]interface{}{
		"Title":  title,
		"Body":   template.HTML(bodyHTML), // bodyHTML is built below from escaped values only
		"Footer": footer,
	})
	return b.String(), err
}

func button(url, label string) string {
	return fmt.Sprintf(`<p style="margin:24px 0"><a href="%s" style="background:#0b85f8;color:#ffffff;text-decoration:none;padding:12px 22px;border-radius:6px;display:inline-block;font-weight:bold">%s</a></p>`,
		html.EscapeString(url), html.EscapeString(label))
}

// Welcome builds the e-mail sent right after a successful registration.
func Welcome(name, to, appURL string) (Message, error) {
	safeName := html.EscapeString(name)
	body := fmt.Sprintf(`<p>Hi %s,</p><p>Welcome aboard! Your account has been created and your personal task list is ready.</p>%s<p>Only you can see your tasks.</p>`,
		safeName, button(appURL, "Open my tasks"))
	htmlBody, err := render("Welcome to Daily Tasks", body, "You received this e-mail because this address was used to create an account.")
	if err != nil {
		return Message{}, err
	}
	return Message{
		To:      to,
		Subject: "Welcome to Daily Tasks",
		HTML:    htmlBody,
		Text:    fmt.Sprintf("Hi %s,\n\nWelcome aboard! Your account has been created.\nOpen your tasks: %s\n", name, appURL),
	}, nil
}

// PasswordReset builds the forgot-password e-mail. link must be the full reset URL containing the token.
func PasswordReset(name, to, link string, ttl time.Duration) (Message, error) {
	minutes := int(ttl.Minutes())
	body := fmt.Sprintf(`<p>Hi %s,</p><p>We received a request to reset your password. Click the button below to choose a new one. The link is valid for %d minutes and can be used once.</p>%s<p style="font-size:13px;color:#6b7280">If the button does not work, copy this address into your browser:<br>%s</p><p>If you did not request this, you can safely ignore this e-mail - your password will not change.</p>`,
		html.EscapeString(name), minutes, button(link, "Reset my password"), html.EscapeString(link))
	htmlBody, err := render("Reset your password", body, "For your security this link expires automatically.")
	if err != nil {
		return Message{}, err
	}
	return Message{
		To:      to,
		Subject: "Reset your Daily Tasks password",
		HTML:    htmlBody,
		Text: fmt.Sprintf("Hi %s,\n\nWe received a request to reset your password. Open this link to choose a new one (valid for %d minutes, single use):\n%s\n\nIf you did not request this, ignore this e-mail.\n",
			name, minutes, link),
	}, nil
}

// PasswordChanged confirms a completed reset.
func PasswordChanged(name, to string) (Message, error) {
	body := fmt.Sprintf(`<p>Hi %s,</p><p>Your password was just changed and all existing sessions were signed out.</p><p>If this was not you, reset your password again immediately.</p>`, html.EscapeString(name))
	htmlBody, err := render("Your password was changed", body, "This is an automatic security notification.")
	if err != nil {
		return Message{}, err
	}
	return Message{
		To:      to,
		Subject: "Your Daily Tasks password was changed",
		HTML:    htmlBody,
		Text:    fmt.Sprintf("Hi %s,\n\nYour password was just changed and all sessions were signed out. If this was not you, reset your password again immediately.\n", name),
	}, nil
}

// ExtractLink returns the first http(s) URL in text (used by tests to read the reset link from a captured e-mail).
func ExtractLink(text string) string {
	for _, field := range strings.Fields(text) {
		if strings.HasPrefix(field, "http://") || strings.HasPrefix(field, "https://") {
			return field
		}
	}
	return ""
}
