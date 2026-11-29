package dto

import "testing"

func TestParseRemoteType(t *testing.T) {
	t.Parallel()

	if v, err := ParseRemoteType(""); err != nil || v != CRemoteDisabled {
		t.Fatal("failed parse remote_disabled type")
	}
	if _, err := ParseRemoteType("qwerty"); err == nil {
		t.Fatal("success parse not numeric string")
	}
	if _, err := ParseRemoteType("999999"); err == nil {
		t.Fatal("success parse not in range numeric string")
	}
	if _, err := ParseRemoteType("1"); err != nil {
		t.Fatal(err)
	}
}
