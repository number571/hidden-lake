package dto

import "testing"

func TestDownloadProcess(t *testing.T) {
	t.Parallel()

	key := NewDownloadProcessKey("aaa", "111", false)
	value := NewDownloadProcessValue(1, 10, 50)

	if key.ToString() != `{"filename":"111","friend":"aaa","public":false}` {
		t.Fatal("invalid key format")
	}
	if value.ToString() != `{"incindex":1,"download":10,"filesize":50}` {
		t.Fatal("invalid value format")
	}

	v := NewDownloadProcess(key, value)

	if v.ToString() != `{"key":{"filename":"111","friend":"aaa","public":false},"value":{"incindex":1,"download":10,"filesize":50}}` {
		t.Fatal("invalid format")
	}

	if v.GetFriend() != "aaa" {
		t.Fatal("get friend")
	}
	if v.GetFileName() != "111" {
		t.Fatal("get filename")
	}
	if v.GetIsPublic() != false {
		t.Fatal("get public")
	}

	if v.GetIncIndex() != 1 {
		t.Fatal("get incindex")
	}
	if v.GetDownload() != 10 {
		t.Fatal("get download")
	}
	if v.GetFileSize() != 50 {
		t.Fatal("get filesize")
	}

	v1, err := LoadDownloadProcess(v.ToBytes())
	if err != nil {
		t.Fatal(err)
	}
	v2, err := LoadDownloadProcess(v.ToString())
	if err != nil {
		t.Fatal(err)
	}
	if v.ToString() != v1.ToString() || v1.ToString() != v2.ToString() {
		t.Fatal("failed equal")
	}

	if _, err := LoadDownloadProcess(struct{}{}); err == nil {
		t.Fatal("success load download process with incorrect type")
	}
	if _, err := LoadDownloadProcess("111"); err == nil {
		t.Fatal("success load download process with incorrect data")
	}
}
