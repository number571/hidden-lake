package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	testutils_gopeer "github.com/number571/go-peer/test/utils"
	"github.com/number571/hidden-lake/internal/adapters/http/pkg/app/config"
	"github.com/number571/hidden-lake/internal/adapters/http/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/flag"
	"github.com/number571/hidden-lake/pkg/api/adapters/http/client"
	"github.com/number571/hidden-lake/pkg/network/adapters"
	testutils "github.com/number571/hidden-lake/test/utils"
)

var (
	tgFlags = flag.NewFlagsBuilder(
		flag.NewFlagBuilder("-v", "--version").
			WithDescription("print version of application"),
		flag.NewFlagBuilder("-h", "--help").
			WithDescription("print information about application"),
		flag.NewFlagBuilder("-p", "--path").
			WithDescription("set path to config, database files").
			WithDefinedValue("."),
		flag.NewFlagBuilder("-n", "--network").
			WithDescription("set network key of connections from build").
			WithDefinedValue(""),
	).Build()
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

const tcPathConfig = "./testdata/"
const tcDataConfig = `settings:
  message_size_bytes: 8192
`

func TestInitApp(t *testing.T) {
	t.Parallel()

	testDeleteFiles(tcPathConfig)
	defer testDeleteFiles(tcPathConfig)

	if err := os.WriteFile(tcPathConfig+"hla-http.yml", []byte(tcDataConfig), 0600); err != nil {
		t.Fatal(err)
	}

	app, err := InitApp([]string{"--path", tcPathConfig}, tgFlags)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := InitApp([]string{"--path", tcPathConfig + "/failed"}, tgFlags); err == nil {
		t.Fatal("success init app with invalid config")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := app.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	}()

	time.Sleep(100 * time.Millisecond)
	cancel()
	<-done
}

func testDeleteFiles(path string) {
	_ = os.RemoveAll(path + settings.CPathYML)
	_ = os.RemoveAll(path + settings.CPathDB)
}

func TestApp(t *testing.T) {
	t.Parallel()

	testDeleteFiles("./")
	defer testDeleteFiles("./")

	// Run application
	cfg, err := config.BuildConfig(settings.CPathYML, &config.SConfig{
		FSettings: &config.SConfigSettings{
			FMessageSizeBytes: 8192,
			FWorkSizeBits:     10,
			FNetworkKey:       "_",
			FDatabaseEnabled:  true,
		},
		FAddress: &config.SAddress{
			FInternal: testutils.TgAddrs[21],
			FExternal: fmt.Sprintf("localhost:%d", testutils.TgAddrs[22]),
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	app := NewApp(cfg, ".")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	doneRun1 := make(chan struct{})
	go func() {
		defer close(doneRun1)
		if err := app.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	}()

	time.Sleep(100 * time.Millisecond)

	intClient := client.NewClient(
		fmt.Sprintf("localhost:%d", testutils.TgAddrs[21]),
		"",
		&http.Client{Timeout: time.Minute},
		adapters.NewSettings(&adapters.SSettings{
			FMessageSizeBytes: 8192,
			FWorkSizeBits:     10,
			FNetworkKey:       "_",
		}),
	)

	err1 := testutils_gopeer.TryN(
		50,
		10*time.Millisecond,
		func() error {
			err := intClient.GetIndex(context.Background(), settings.CAppAdapterName)
			return err
		},
	)
	if err1 != nil {
		t.Fatal(err1)
	}

	msgBytes := []byte("hello, world!")
	msgBytes = append(msgBytes, random.NewRandom().GetBytes(uint64(8192-layer1.CMessageHeadSize-len(msgBytes)))...) //nolint:gosec
	netMsg := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: layer1.NewSettings(&layer1.SSettings{
				FWorkSizeBits: 10,
				FNetworkKey:   "_",
			}),
		}),
		msgBytes,
	)

	if err := intClient.ProduceMessage(ctx, netMsg); err != nil {
		t.Fatal(err)
	}

	extClient := client.NewClient(
		fmt.Sprintf("localhost:%d", testutils.TgAddrs[22]),
		"",
		&http.Client{Timeout: time.Minute},
		adapters.NewSettings(&adapters.SSettings{
			FMessageSizeBytes: 8192,
			FWorkSizeBits:     10,
			FNetworkKey:       "_",
		}),
	)

	msg2Bytes := []byte("hello, world!")
	msg2Bytes = append(msg2Bytes, random.NewRandom().GetBytes(uint64(8192-layer1.CMessageHeadSize-len(msg2Bytes)))...) //nolint:gosec
	net2Msg := layer1.NewMessage(
		layer1.NewConstructSettings(&layer1.SConstructSettings{
			ISettings: layer1.NewSettings(&layer1.SSettings{
				FWorkSizeBits: 10,
				FNetworkKey:   "_",
			}),
		}),
		msg2Bytes,
	)

	if err := extClient.ProduceMessage(ctx, net2Msg); err != nil {
		t.Fatal(err)
	}

	// try twice running
	doneDouble := make(chan struct{})
	go func() {
		defer close(doneDouble)
		if err := app.Run(ctx); err == nil {
			t.Error("success double run")
		}
	}()

	<-doneDouble
	cancel()
	<-doneRun1

	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()

	doneRun2 := make(chan struct{})
	go func() {
		defer close(doneRun2)
		if err := app.Run(ctx1); err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	}()
	time.Sleep(100 * time.Millisecond)
	cancel1()
	<-doneRun2
}
