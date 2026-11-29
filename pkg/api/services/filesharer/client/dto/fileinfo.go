package dto

import (
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/number571/go-peer/pkg/encoding"
)

var (
	_ IFileInfo = &sFileInfo{}
)

type sFileInfo struct {
	FName string `json:"name"`
	FSize uint64 `json:"size"`
	FHash string `json:"hash"`
}

func NewFileInfo(pName string) (IFileInfo, error) {
	stat, err := os.Stat(pName)
	if os.IsNotExist(err) || stat.IsDir() {
		return nil, os.ErrNotExist
	}
	hash, err := getFileHash(pName)
	if err != nil {
		return nil, err
	}
	size, err := getFileSize(pName)
	if err != nil {
		return nil, err
	}
	return &sFileInfo{
		FName: filepath.Base(pName),
		FHash: hash,
		FSize: size,
	}, nil
}

func LoadFileInfo(pData interface{}) (IFileInfo, error) {
	var fileInfoBytes []byte

	switch x := pData.(type) {
	case []byte:
		fileInfoBytes = x
	case string:
		fileInfoBytes = []byte(x)
	default:
		return nil, ErrUnknownType
	}

	info := &sFileInfo{}
	if err := encoding.DeserializeJSON(fileInfoBytes, info); err != nil {
		return nil, errors.Join(ErrDecodeInfo, err)
	}

	if ok := isValidHexHash(info.FHash); !ok {
		fmt.Println(info.FHash)
		return nil, ErrInvalidHash
	}

	return info, nil
}

func (p *sFileInfo) GetName() string {
	return p.FName
}

func (p *sFileInfo) GetHash() string {
	return p.FHash
}

func (p *sFileInfo) GetSize() uint64 {
	return p.FSize
}

func (p *sFileInfo) ToBytes() []byte {
	d, _ := encoding.SerializeJSON(p)
	return d
}

func (p *sFileInfo) ToString() string {
	return string(p.ToBytes())
}

func isValidHexHash(hash string) bool {
	v, err := hex.DecodeString(hash)
	if err != nil {
		return false
	}
	return len(v) == CTrimHashSize
}

func getFileSize(filename string) (uint64, error) {
	stat, err := os.Stat(filename)
	if err != nil {
		return 0, err
	}
	return uint64(stat.Size()), nil //nolint:gosec
}

func getFileHash(filename string) (string, error) {
	f, err := os.Open(filename) //nolint:gosec
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha512.New384()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return encoding.HexEncode(h.Sum(nil)[:CTrimHashSize]), nil
}
