package stream

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/crypto/hashing"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/encoding"
	hls_filesharer_settings "github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
	hls_config "github.com/number571/hidden-lake/pkg/api/kernel/config"
	fileinfo "github.com/number571/hidden-lake/pkg/api/services/filesharer/client/dto"
	"github.com/number571/hidden-lake/pkg/network/request"
	"github.com/number571/hidden-lake/pkg/network/response"
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestStreamReader(t *testing.T) {
	t.Parallel()

	inputPath := "./testdata/"
	filename := "file.txt"
	tempname := "hls-filesharer-bf880b2a.tmp"

	_ = os.Remove(inputPath + tempname)
	defer func() { _ = os.Remove(inputPath + tempname) }()

	fileBytes, err := os.ReadFile(inputPath + filename)
	if err != nil {
		t.Fatal(err)
	}

	offset := 100
	if err := os.WriteFile(inputPath+tempname, fileBytes[:offset], 0600); err != nil {
		t.Fatal(err)
	}

	stream, err := BuildStreamReader(
		context.Background(),
		0,
		inputPath+tempname,
		"alias_name",
		newTsHLSClient(0, fileBytes, offset),
		newFileInfoFromBytes(filename, fileBytes),
		false,
		func(u uint64) {},
	)
	if err != nil {
		t.Fatal(err)
	}

	r := make([]byte, 0, 128)
	b := make([]byte, 1)
	for {
		n, err := stream.Read(b)
		if err != nil {
			if errors.Is(err, io.EOF) {
				r = append(r, b[0])
				break
			}
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatal("n != 1")
		}
		r = append(r, b[0])
	}

	if string(r) != string(fileBytes) {
		t.Fatal("string(r) != string(fileBytes)")
	}

	_ = os.Remove(inputPath + tempname)

	stream2, err := BuildStreamReader(
		context.Background(),
		0,
		inputPath+tempname,
		"alias_name",
		newTsHLSClient(1, fileBytes, 0),
		newFileInfoFromBytes(filename, fileBytes),
		false,
		func(u uint64) {},
	)
	if err != nil {
		t.Fatal(err)
	}

	for {
		n, err := stream2.Read(b)
		if err != nil {
			if errors.Is(err, io.EOF) {
				t.Fatal("none invalid hash error (1)")
			}
			if errors.Is(err, ErrGotAnotherHash) {
				break // ok
			}
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatal("n != 1")
		}
	}

	_ = os.Remove(inputPath + tempname)
	stream3, err := BuildStreamReader(
		context.Background(),
		0,
		inputPath+tempname,
		"alias_name",
		newTsHLSClient(2, fileBytes, 0),
		newFileInfoFromBytes(filename, fileBytes),
		false,
		func(u uint64) {},
	)
	if err != nil {
		t.Fatal(err)
	}

	for {
		n, err := stream3.Read(b)
		if err != nil {
			if errors.Is(err, io.EOF) {
				t.Fatal("none invalid hash error (2)")
			}
			if errors.Is(err, ErrInvalidHash) {
				break // ok
			}
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatal("n != 1")
		}
	}

	_ = os.Remove(inputPath + tempname)
	stream4, err := BuildStreamReader(
		context.Background(),
		0,
		inputPath+tempname,
		"alias_name",
		newTsHLSClient(3, fileBytes, 0),
		newFileInfoFromBytes(filename, fileBytes),
		false,
		func(u uint64) {},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stream4.Read(b); !errors.Is(err, ErrLoadFileChunk) {
		t.Fatal("success read with invalid load chunk")
	}

	_ = os.Remove(inputPath + tempname)
	stream5, err := BuildStreamReader(
		context.Background(),
		0,
		inputPath+tempname,
		"alias_name",
		newTsHLSClient(4, fileBytes, 0),
		newFileInfoFromBytes(filename, fileBytes),
		false,
		func(u uint64) {},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := stream5.Read(b); !errors.Is(err, ErrInvalidResponseCode) {
		t.Fatal("success read with invalid response code")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	_ = os.Remove(inputPath + tempname)
	stream6, err := BuildStreamReader(
		ctx,
		0,
		inputPath+tempname,
		"alias_name",
		newTsHLSClient(4, fileBytes, 0),
		newFileInfoFromBytes(filename, fileBytes),
		false,
		func(u uint64) {},
	)
	if err != nil {
		t.Fatal(err)
	}

	cancel()

	if _, err := stream6.Read(b); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("success read with closed pipe")
	}
}

var (
	_ hlk_client.IClient = &tsHLSClient{}
)

type tsHLSClient struct {
	fCounter   int
	fErrType   int
	fFileBytes []byte
}

func newTsHLSClient(pErrType int, pFileBytes []byte, pOffset int) *tsHLSClient {
	return &tsHLSClient{
		fFileBytes: pFileBytes,
		fErrType:   pErrType,
		fCounter:   pOffset,
	}
}

func (p *tsHLSClient) GetIndex(context.Context) error { return nil }
func (p *tsHLSClient) GetSettings(context.Context) (hls_config.IConfigSettings, error) {
	return &hls_config.SConfigSettings{
		FPayloadSizeBytes: 197 + 1, // gRespSize + 1
	}, nil
}

func (p *tsHLSClient) GetOnlines(context.Context) ([]string, error) { return nil, nil }
func (p *tsHLSClient) DelOnline(context.Context, string) error      { return nil }

func (p *tsHLSClient) GetFriends(context.Context, scheme.ISchemeType) (map[string]layer2.IParticipantKey, error) {
	return nil, nil
}

func (p *tsHLSClient) AddFriend(context.Context, string, layer2.IParticipantKey) error { return nil }
func (p *tsHLSClient) DelFriend(context.Context, string) error                         { return nil }

func (p *tsHLSClient) GetConnections(context.Context) ([]string, error) { return nil, nil }
func (p *tsHLSClient) AddConnection(context.Context, string) error      { return nil }
func (p *tsHLSClient) DelConnection(context.Context, string) error      { return nil }

func (p *tsHLSClient) SendRequest(context.Context, string, request.IRequest) error {
	return nil
}

func (p *tsHLSClient) FetchRequest(c context.Context, s string, r request.IRequest) (response.IResponse, error) {
	var resp response.IResponseBuilder
	switch {
	case strings.Contains(r.GetPath(), "/info"):
		fileInfo := newFileInfoFromBytes("file.txt", p.fFileBytes)
		d, _ := encoding.SerializeJSON(fileInfo)
		resp = response.NewResponseBuilder().WithCode(200).WithBody(d)
	case strings.Contains(r.GetPath(), "/load"):
		switch p.fErrType {
		case 3:
			return nil, errors.New("error") //nolint: err113
		case 4:
			return response.NewResponseBuilder().
				WithCode(500).
				WithHead(map[string]string{}).
				WithBody([]byte{}).Build(), nil
		}
		const localChunk = 5
		var respBytes []byte
		if p.fCounter+localChunk >= len(p.fFileBytes) {
			respBytes = p.fFileBytes[p.fCounter : p.fCounter+localChunk]
			p.fCounter += localChunk
		} else {
			respBytes = p.fFileBytes[p.fCounter:len(p.fFileBytes)]
			p.fCounter += len(p.fFileBytes) - p.fCounter
		}
		hash := "bf880b2af9d0babacc67a988d2b7b9b6630e131d"[:hls_filesharer_settings.CTrimHashSizeOnLoad]
		switch p.fErrType {
		case 0:
			// ok
		case 1:
			hash = "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"
		case 2:
			respBytes[0] ^= 1
		}
		resp = response.NewResponseBuilder().
			WithCode(200).
			WithHead(map[string]string{
				"Content-Type": api.CApplicationOctetStream,
				hls_filesharer_settings.CHeaderFileHashOnLoad: hash,
			}).
			WithBody(respBytes)
	default:
		return nil, errors.New("unknown path") //nolint:err113
	}
	return resp.Build(), nil
}

type sFileInfo struct {
	FName string
	FHash string
	FSize uint64
}

func newFileInfoFromBytes(pName string, b []byte) fileinfo.IFileInfo { //nolint: unparam
	return &sFileInfo{
		FName: pName,
		FHash: hashing.NewHasher(b).ToString()[:hls_filesharer_settings.CTrimHashSizeOnInfo],
		FSize: uint64(len(b)),
	}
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

func TestStreamReaderExtra(t *testing.T) {
	t.Parallel()

	fileBytes, err := os.ReadFile("./testdata/file.txt")
	if err != nil {
		t.Fatal(err)
	}
	fInfo := newFileInfoFromBytes("file.txt", fileBytes)
	tmpDir := t.TempDir()

	// 1. Временный файл больше ожидаемого размера (invalidSize) -> пересоздаётся
	oversizedTmp := filepath.Join(tmpDir, "oversized.tmp")
	if err := os.WriteFile(oversizedTmp, make([]byte, len(fileBytes)+50), 0600); err != nil {
		t.Fatal(err)
	}
	stream1, err := BuildStreamReader(
		context.Background(),
		0,
		oversizedTmp,
		"alias_name",
		newTsHLSClient(0, fileBytes, 0),
		fInfo,
		false,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(stream1)
	if err != nil {
		t.Fatalf("expected successful read after recreating oversized temp file, got %v", err)
	}
	if !bytes.Equal(got, fileBytes) {
		t.Fatal("data mismatch after recreating oversized temp file")
	}

	// 2. Просроченный временный файл (ModTime старше 30 дней) -> пересоздаётся
	expiredTmp := filepath.Join(tmpDir, "expired.tmp")
	if err := os.WriteFile(expiredTmp, []byte("corrupted-old-prefix"), 0600); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-35 * 24 * time.Hour)
	if err := os.Chtimes(expiredTmp, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	stream2, err := BuildStreamReader(
		context.Background(),
		0,
		expiredTmp,
		"alias_name",
		newTsHLSClient(0, fileBytes, 0),
		fInfo,
		false,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	got2, err := io.ReadAll(stream2)
	if err != nil {
		t.Fatalf("expected successful read after recreating expired temp file, got %v", err)
	}
	if !bytes.Equal(got2, fileBytes) {
		t.Fatal("data mismatch after recreating expired temp file")
	}

	// 3. Ошибка записи в temp-файл (ErrAppendToTempFile), когда temp-файл переведён в read-only (0400)
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		roTmp := filepath.Join(tmpDir, "readonly.tmp")
		stream3, err := BuildStreamReader(
			context.Background(),
			0,
			roTmp,
			"alias_name",
			newTsHLSClient(0, fileBytes, 0),
			fInfo,
			false,
			nil,
		)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(roTmp, 0400); err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, 8)
		if _, err := stream3.Read(buf); !errors.Is(err, ErrAppendToTempFile) {
			t.Fatalf("expected ErrAppendToTempFile, got %v", err)
		}
	}
}
