package extras_test

import (
	"fmt"
	"testing"
)

func TestTheHotelsOwnPageUsesTheDirectSellersPrice(t *testing.T) {
	h := newHotel(t)
	own := h.channel(t, "Own website", "direct", 0)
	h.owner.Do("POST", "/api/extras", &h.prop, fmt.Sprintf(`{"name":"Breakfast","kind":"service","unit":"each","price":150000,"channelPrices":[{"channelId":%q,"price":130000}]}`, own)).Want(t, 201)
	if x := find(h.list(t, h.desk, "?source=website"), "Breakfast"); x == nil || x.Price != 130000 {
		t.Fatalf("website price %+v", x)
	}
}
