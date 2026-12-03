package siteprofile_test

import "testing"

func TestTheSiteIsHiddenFromSearchEnginesUntilTheOwnerTurnsItOn(t *testing.T) {
	h := newHotel(t)
	if h.get(t).Indexable {
		t.Fatal("a new site must not be indexable")
	}
	h.mgr.Do("PUT", "/api/site/indexable", &h.prop, `{"on":true}`).Want(t, 403)
	h.owner.Do("PUT", "/api/site/indexable", &h.prop, `{"on":true}`).Want(t, 204)
	if !h.get(t).Indexable {
		t.Fatal("the setting was not kept")
	}
	h.owner.Do("PUT", "/api/site/indexable", &h.prop, `{"on":false}`).Want(t, 204)
	if h.get(t).Indexable {
		t.Fatal("the setting was not turned off")
	}
}
