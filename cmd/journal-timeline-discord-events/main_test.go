package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOwnedItemsAreKnownByTheirOpening(t *testing.T) {
	for body, want := range map[string]bool{
		"Went to [Bowling](ref:discord_event_000001)":       true,
		"Both went to [Bowling](ref:discord_event_000001)":  true,
		"Signed up for [Bowling](ref:discord_event_000001)": true,
		"A long table of the group eating wings":            false,
	} {
		if got := owned(timelineItem{Body: body}); got != want {
			t.Errorf("owned(%q) = %v", body, got)
		}
	}
}

func TestAnItemHoldsADateWithinADayAndAHalf(t *testing.T) {
	item := timelineItem{OccurredAt: 1000000}
	if !sameDate(item, 1000000+30*3600) || sameDate(item, 1000000-7*86400) {
		t.Error("sameDate window is wrong")
	}
	if !cites(timelineItem{Sources: []string{"message_000001", "discord_event_000002"}}, "discord_event_000002") {
		t.Error("cites missed a source")
	}
}

func TestOnlyPeopleStoresOwnMissMeansNobodyHasTheHandle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/identities/resolve" {
			// Go's router: no such route here.
			http.NotFound(w, r)
			return
		}
		// people-store's own miss, as it answers one.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found: no person has discord 100"}`))
	}))
	defer server.Close()
	right := &importer{peopleURL: server.URL, personByDiscord: map[string]*person{}}
	if found, err := right.personOf("100"); err != nil || found != nil {
		t.Errorf("people-store's own miss = %+v %v, want nobody and no error", found, err)
	}
	wrong := &importer{peopleURL: server.URL + "/wrong", personByDiscord: map[string]*person{}}
	if found, err := wrong.personOf("100"); err == nil {
		t.Errorf("a router 404 = %+v, want an error, not nobody", found)
	}
}
