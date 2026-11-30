package housekeeping_test

import (
	"fmt"
	"testing"
	"time"
)

// Issues-escalated board: a problem nobody took in 30 minutes goes to the owner.
func TestAProblemNobodyTookInHalfAnHourGoesToTheOwner(t *testing.T) {
	h := newHotel(t, 1)
	owner := h.w.Member(h.w.OrgA, nil, "owner")
	ticket := idOf(t, h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Safe will not lock"}`, h.roomID("101"))).Want(t, 201))

	owner.Do("GET", "/api/maintenance-tickets", &h.prop, "").Want(t, 200, `"escalated":false`, `"askedBy":"`+h.keeper.Name+`"`)
	h.w.Advance(31 * time.Minute)
	owner.Do("GET", "/api/maintenance-tickets", &h.prop, "").Want(t, 200, `"escalated":true`, `"waitingMin":31`)

	// somebody taking it in ends the wait
	h.mgr.Do("PATCH", "/api/maintenance-tickets/"+ticket, &h.prop, `{"status":"in_progress"}`).Want(t, 204)
	owner.Do("GET", "/api/maintenance-tickets", &h.prop, "").Want(t, 200, `"escalated":false`)
}

// Issues-hold board: the row says who stopped the night.
func TestStopSellingTonightNamesWhoStoppedIt(t *testing.T) {
	h := newHotel(t, 1)
	ticket := idOf(t, h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":"Safe will not lock"}`, h.roomID("101"))).Want(t, 201))
	h.mgr.Do("GET", "/api/maintenance-tickets", &h.prop, "").Want(t, 200, `"stoppedBy":""`)
	h.desk.Do("POST", "/api/maintenance-tickets/"+ticket+"/stop-tonight", &h.prop, "").Want(t, 200)
	h.mgr.Do("GET", "/api/maintenance-tickets", &h.prop, "").Want(t, 200, `"stoppedBy":"`+h.desk.Name+`"`)
}
