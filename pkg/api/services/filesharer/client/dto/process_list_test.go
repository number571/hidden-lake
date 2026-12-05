package dto

import (
	"testing"
)

func TestDownloadProcessList(t *testing.T) {
	t.Parallel()

	v := `[
	   {"key":{"friend":"aaa","name":"111","public":false},"value":{"incindex":1,"download":10,"filesize":50}},
	   {"key":{"friend":"bbb","name":"222","public":false},"value":{"incindex":2,"download":20,"filesize":60}},
	   {"key":{"friend":"ccc","name":"333","public":false},"value":{"incindex":3,"download":30,"filesize":70}}
]`

	if _, err := LoadDownloadProcessList(v); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDownloadProcessList([]byte(v)); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDownloadProcessList(struct{}{}); err == nil {
		t.Fatal("success load download process list with incorrect type")
	}
	if _, err := LoadDownloadProcessList("111"); err == nil {
		t.Fatal("success load download process list with incorrect data")
	}
}
