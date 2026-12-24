package world

import "testing"

func TestSessionNPCTalkedPersistence(t *testing.T) {
	session := NewSession()
	if session.NPCTalked("villager_hub_0") {
		t.Error("fresh session NPCTalked = true; want false")
	}
	if session.MarkNPCTalked("") {
		t.Error("MarkNPCTalked(empty) = true; want false")
	}
	var nilSession *Session
	if nilSession.MarkNPCTalked("x") || nilSession.NPCTalked("x") {
		t.Error("nil session talked methods must return false")
	}

	if !session.MarkNPCTalked("villager_hub_0") {
		t.Fatal("MarkNPCTalked = false; want true")
	}
	if !session.NPCTalked("villager_hub_0") {
		t.Error("NPCTalked after mark = false; want true")
	}
	// Talked state survives a location swap.
	session.SetCurrentLocation(LocationArkSite)
	session.SetCurrentLocation(LocationHub)
	if !session.NPCTalked("villager_hub_0") {
		t.Error("talked state lost after location swap")
	}
	// A new session resets talked state.
	if NewSession().NPCTalked("villager_hub_0") {
		t.Error("new session remembers old talk; want reset")
	}
}
