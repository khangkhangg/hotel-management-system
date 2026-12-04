package housekeeping_test

import (
	"fmt"
	"strings"
	"testing"
)

// The limit is 1000 letters. A Vietnamese note takes 2 or 3 bytes a letter, so counting bytes cut it off at about 400.
func TestHousekeepingWritesAVietnameseProblemOf960Letters(t *testing.T) {
	h := newHotel(t, 3)
	note := strings.Repeat("Đèn ngủ hỏng ổ cắm cháy ", 40)
	h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":%q}`, h.roomID("101"), note)).Want(t, 201)
	h.keeper.Do("POST", "/api/maintenance-tickets", &h.prop, fmt.Sprintf(`{"roomId":%q,"description":%q}`, h.roomID("101"), strings.Repeat("a", 1001))).Want(t, 400, "1000 letters")
}
