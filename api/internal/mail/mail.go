// Package mail sends email, plain text with an optional HTML version. Everything that sends mail depends on the Sender interface,
// so tests use the in-memory Fake and production uses SMTP.
package mail

import (
	"context"
	"html"
	"strings"
)

type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string // optional; when set, mail clients that show HTML get it and the rest get Text
}

// HTMLBody turns plain text into a small HTML mail with the hotel logo on top. The logo sits in a box
// that keeps its shape, so a tall or wide picture cannot stretch the mail. logo may be empty.
func HTMLBody(logo, hotel, text string) string {
	var b strings.Builder
	b.WriteString(`<div style="font-family:Arial,sans-serif;font-size:15px;line-height:1.5;color:#1a1a1a;max-width:560px">`)
	if logo != "" {
		b.WriteString(`<img src="` + html.EscapeString(logo) + `" alt="` + html.EscapeString(hotel) + `" style="display:block;width:auto;height:auto;max-width:200px;max-height:64px;margin:0 0 16px">`)
	}
	b.WriteString(`<p>` + strings.ReplaceAll(html.EscapeString(strings.TrimSpace(text)), "\n", "<br>") + `</p></div>`)
	return b.String()
}

type Sender interface {
	Send(ctx context.Context, m Message) error
}
