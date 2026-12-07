package utils

import (
	"testing"

	"github.com/number571/hidden-lake/pkg/api/services/filesharer/client/dto"
)

func TestDownloadProcessKeysToString(t *testing.T) {
	t.Parallel()

	pkeys := []dto.IDownloadProcessKey{
		dto.NewDownloadProcessKey("aaa", "111", false),
		dto.NewDownloadProcessKey("bbb", "222", false),
		dto.NewDownloadProcessKey("ccc", "333", false),
	}

	v := DownloadProcessKeysToString(pkeys)
	except := `[{"filename":"111","friend":"aaa","public":false},{"filename":"222","friend":"bbb","public":false},{"filename":"333","friend":"ccc","public":false}]`
	if v != except {
		t.Fatal("invalid string of process keys list")
	}
}

func TestGetFileInfoList(t *testing.T) {
	t.Parallel()

	_, _, err := GetListFiles("./testdata", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := GetListFiles("./testdata/not_found", 1, 1); err != nil {
		t.Fatal(err) // return []
	}
}

func TestFileNameIsInvalid(t *testing.T) {
	t.Parallel()

	if ok := FileNameIsInvalid(""); !ok {
		t.Fatal("file name valid with void string")
	}
	if ok := FileNameIsInvalid("\x01"); !ok {
		t.Fatal("file name valid with not graphic char")
	}
	if ok := FileNameIsInvalid("/abc/file.txt"); !ok {
		t.Fatal("file name valid with path exist")
	}
	if ok := FileNameIsInvalid("file.txt"); ok {
		t.Fatal("file name is invalid but should be ok")
	}
}
