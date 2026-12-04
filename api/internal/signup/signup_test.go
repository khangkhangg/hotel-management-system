package signup_test

import (
	"fmt"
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

// Two hotels in different towns are both called "Sunrise Hotel". The second owner must still get an invite.
func TestASecondHotelWithTheSameNameStillGetsItsInvite(t *testing.T) {
	w := testkit.New(t, signup.Mount, staff.Mount)
	w.Anon("POST", "/api/sign-up", `{"hotel":"Sunrise Hotel","email":"first@sunrise.example","timeZone":"Asia/Ho_Chi_Minh","currency":"VND"}`).Want(t, 204)
	w.Anon("POST", "/api/sign-up", `{"hotel":"Sunrise Hotel","email":"second@sunrise.example","timeZone":"Asia/Ho_Chi_Minh","currency":"VND"}`).Want(t, 204)
	sent := w.Mail.Sent()
	if len(sent) != 2 || sent[1].To != "second@sunrise.example" {
		t.Fatalf("the second owner got no invite: %+v", sent)
	}
}

// A hotel named in Thai, Chinese or Arabic has no letters a web address can hold, and still has to sign up.
func TestAHotelNamedInAnotherScriptCanSignUp(t *testing.T) {
	w := testkit.New(t, signup.Mount, staff.Mount)
	for i, name := range []string{"โรงแรมซันไรส์", "阳光酒店", "فندق الشروق"} {
		w.Anon("POST", "/api/sign-up", fmt.Sprintf(`{"hotel":%q,"email":"owner%d@scripts.example","timeZone":"Asia/Bangkok","currency":"THB"}`, name, i)).Want(t, 204)
	}
	if n := len(w.Mail.Sent()); n != 3 {
		t.Fatalf("%d invites for 3 hotels", n)
	}
	w.Anon("POST", "/api/sign-up", `{"hotel":"!!!","email":"nothing@scripts.example","timeZone":"Asia/Bangkok","currency":"THB"}`).Want(t, 400) // no letter or digit in any script
}
