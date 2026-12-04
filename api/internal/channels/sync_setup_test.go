package channels_test

import (
	"testing"

	"hotelpms/api/internal/booking"
	"hotelpms/api/internal/channels"
	"hotelpms/api/internal/folio"
	"hotelpms/api/internal/rooms"
	"hotelpms/api/internal/testkit"
	"hotelpms/api/internal/yieldrules"
)

// A hotel switches a booking-site connection on, but the server has no key for it. Pressing "Sync now" must say
// what is missing, in plain words, and not answer "something went wrong".
func TestSyncNowSaysWhatIsMissingWhenTheServerHasNoKeyForTheConnection(t *testing.T) {
	w := testkit.New(t, rooms.Mount, booking.Mount, folio.Mount, yieldrules.Mount, channels.Mount(channels.Real(func(string) string { return "" })))
	manager := w.Member(w.OrgA, &w.A1, "manager")
	manager.Do("PUT", "/api/channel", &w.A1, `{"mode":"direct","provider":"agoda","externalHotelId":"H1","baseUrl":"https://ota.example.com/connect","secretSetting":"NO_SUCH_KEY","enabled":true}`).Want(t, 200)
	manager.Do("POST", "/api/channel/sync", &w.A1, "").Want(t, 409, "channel_setup", "not set on the server")
}
