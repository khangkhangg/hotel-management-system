// Package mail sends email, plain text with an optional HTML version. Everything that sends mail depends on the Sender interface,
// so tests use the in-memory Fake and production uses SMTP.
package mail

import "context"

type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string // optional; when set, mail clients that show HTML get it and the rest get Text
}

type Sender interface {
	Send(ctx context.Context, m Message) error
}
