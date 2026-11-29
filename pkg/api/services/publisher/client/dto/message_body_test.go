package dto

import (
	"testing"
	"time"
)

func TestMessageBody(t *testing.T) {
	t.Parallel()

	body := NewMessageBody([]byte("hello, world!"), time.Time{})
	if body.ToString() != `{"d":"aGVsbG8sIHdvcmxkIQ==","t":18446744011573954816}` {
		t.Fatal("invalid conv body to string")
	}

	if _, err := LoadMessageBody(struct{}{}); err == nil {
		t.Fatal("success load with invalid type")
	}
	if _, err := LoadMessageBody("1"); err == nil {
		t.Fatal("success load with invalid head string")
	}
	if _, err := LoadMessageBody([]byte{111}); err == nil {
		t.Fatal("success load with invalid head bytes")
	}
	if _, err := LoadMessageBody(`{"d":"AAA=","t":"ABC"}`); err == nil {
		t.Fatal("success load with invalid head params")
	}
	if _, err := LoadMessageBody(`{"d":"AAA=","t":1}`); err != nil {
		t.Fatal(err)
	}
}
