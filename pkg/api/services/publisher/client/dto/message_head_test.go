package dto

import (
	"testing"
)

func TestPanicMessageHead(t *testing.T) {
	t.Parallel()

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("nothing panics")
		}
	}()

	_ = NewMessageHead(0, "")
}

func TestMessageHead(t *testing.T) {
	t.Parallel()

	head := NewMessageHead(CIncomingState, "0000000000000000000000")
	if head.ToString() != `{"s":1,"u":"0000000000000000000000"}` {
		t.Fatal("invalid conv head to string")
	}

	if _, err := LoadMessageHead(struct{}{}); err == nil {
		t.Fatal("success load with invalid type")
	}
	if _, err := LoadMessageHead("1"); err == nil {
		t.Fatal("success load with invalid head string")
	}
	if _, err := LoadMessageHead([]byte{111}); err == nil {
		t.Fatal("success load with invalid head bytes")
	}
	if _, err := LoadMessageHead(`{"s":0,"u":"0000000000000000000000"}`); err == nil {
		t.Fatal("success load with invalid head params")
	}
	if _, err := LoadMessageHead(`{"s":1,"u":"0"}`); err == nil {
		t.Fatal("success load with invalid head params")
	}
	if _, err := LoadMessageHead(`{"s":1,"u":"0000000000000000000000"}`); err != nil {
		t.Fatal(err)
	}
}
