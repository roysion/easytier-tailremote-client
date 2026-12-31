package server

import "testing"

func TestAcceptURLToken(t *testing.T) {
	s := &Server{Token: "session-token", URLToken: "once-token"}

	if !s.acceptURLToken("once-token") {
		t.Fatal("one-time token should be accepted")
	}
	if s.acceptURLToken("once-token") {
		t.Fatal("one-time token should be consumed")
	}
	if !s.acceptURLToken("session-token") {
		t.Fatal("session token should be accepted repeatedly")
	}
	if !s.acceptURLToken("session-token") {
		t.Fatal("session token should be reusable")
	}
	if s.acceptURLToken("wrong") {
		t.Fatal("wrong token should be rejected")
	}
}
