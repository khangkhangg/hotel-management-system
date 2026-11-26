package signup_test

import (
	"regexp"
	"testing"

	"hotelpms/api/internal/signup"
	"hotelpms/api/internal/staff"
	"hotelpms/api/internal/testkit"
)

var link = regexp.MustCompile(`/invite/([A-Za-z0-9_-]+)`)

func TestSigningUpMakesTheHotelAndEmailsTheOwnerAnInviteOnce(t *testing.T) {
	w := testkit.New(t, signup.Mount, staff.Mount)
	body := `{"hotel":"Grand Test","email":"Owner@New.example","timeZone":"Asia/Ho_Chi_Minh","currency":"VND"}`

	w.Anon("POST", "/api/sign-up", body).Want(t, 204)
	sent := w.Mail.Sent()
	if len(sent) != 1 || sent[0].To != "owner@new.example" {
		t.Fatalf("mail sent: %+v", sent)
	}
	m := link.FindStringSubmatch(sent[0].Text)
	if m == nil {
		t.Fatalf("no invite link in %q", sent[0].Text)
	}
	w.Anon("GET", "/api/invites/"+m[1], "").Want(t, 200, `"organizationName":"Grand Test"`, `"role":"owner"`)

	// The same address again says nothing new, so the form cannot be used to find out who runs a hotel.
	w.Anon("POST", "/api/sign-up", body).Want(t, 204)
	if n := len(w.Mail.Sent()); n != 1 {
		t.Fatalf("%d mails after a second sign-up", n)
	}
}

func TestASignUpThatIsRefusedLeavesNothingBehind(t *testing.T) {
	w := testkit.New(t, signup.Mount)
	w.Anon("POST", "/api/sign-up", `{"hotel":"Grand Test","email":"a@b.example","timeZone":"Mars/Base","currency":"VND"}`).Want(t, 400, "time zone")
	w.Anon("POST", "/api/sign-up", `{"hotel":"Grand Test","email":"not an email","timeZone":"UTC","currency":"VND"}`).Want(t, 400, "email")
	w.Anon("POST", "/api/sign-up", `{"hotel":"  ","email":"a@b.example","timeZone":"UTC","currency":"VND"}`).Want(t, 400, "hotel")
	w.Anon("POST", "/api/sign-up", `{"hotel":"Grand Test","email":"a@b.example","timeZone":"UTC","currency":"dong"}`).Want(t, 400, "currency")
	if n := len(w.Mail.Sent()); n != 0 {
		t.Fatalf("%d mails after refused sign-ups", n)
	}
	w.Mail.FailNext()
	w.Anon("POST", "/api/sign-up", `{"hotel":"Grand Test","email":"a@b.example","timeZone":"UTC","currency":"VND"}`).Want(t, 503, "email_failed")
	// Because nothing was kept, the same address can still start a hotel.
	w.Anon("POST", "/api/sign-up", `{"hotel":"Grand Test","email":"a@b.example","timeZone":"UTC","currency":"VND"}`).Want(t, 204)
}
