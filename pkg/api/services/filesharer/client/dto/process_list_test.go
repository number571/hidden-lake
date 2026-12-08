package dto

import (
	"testing"
)

func TestDownloadProcessList(t *testing.T) {
	t.Parallel()

	v := `[
	   {"k":{"n":"111","f":"aaa","p":false},"v":{"i":1,"d":10,"s":50}},
	   {"k":{"n":"222","f":"bbb","p":false},"v":{"i":2,"d":20,"s":60}},
	   {"k":{"n":"333","f":"ccc","p":false},"v":{"i":3,"d":30,"s":70}}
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
