package app

import (
	"context"
	"errors"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/crypto/asymmetric"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2/hybrid"
	testutils_gopeer "github.com/number571/go-peer/test/utils"
	"github.com/number571/hidden-lake/internal/kernel/pkg/app/config"
	pkg_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/flag"
	"github.com/number571/hidden-lake/pkg/api/kernel/client"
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

const (
	tcTestdataPath = "./testdata/"
	tcPathDB       = pkg_settings.CPathDB
	tcPathConfig   = pkg_settings.CPathYML
	tcPathKey      = pkg_settings.CPathKey
	tcPathPubKey   = pkg_settings.CPathPubKey
)

func testDeleteFiles(prefixPath string) {
	_ = os.RemoveAll(prefixPath + tcPathDB)
	_ = os.RemoveAll(prefixPath + tcPathConfig)
	_ = os.RemoveAll(prefixPath + tcPathKey)
	_ = os.RemoveAll(prefixPath + tcPathPubKey)
}

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestInitApp(t *testing.T) {
	t.Parallel()

	testDeleteFiles(tcTestdataPath)
	defer testDeleteFiles(tcTestdataPath)

	if _, err := InitApp([]string{"--path", tcTestdataPath}, tgFlags); err != nil {
		t.Fatal(err)
	}
	if _, err := InitApp([]string{"--path", tcTestdataPath + "/success/1"}, tgFlags); err != nil {
		t.Fatal(err)
	}
	if _, err := InitApp([]string{"--path", tcTestdataPath + "/failed/1"}, tgFlags); err == nil {
		t.Fatal("success init app with invalid config")
	}
	if _, err := InitApp([]string{"--path", tcTestdataPath + "/failed/2"}, tgFlags); err == nil {
		t.Fatal("success init app with invalid priv key")
	}
}

func TestApp(t *testing.T) {
	t.Parallel()

	testDeleteFiles("./")
	defer testDeleteFiles("./")

	// Run application
	cfg, err := config.BuildConfig(tcPathConfig, &config.SConfig{
		FSettings: &config.SConfigSettings{
			FMessageSizeBytes: (8 << 10),
			FWorkSizeBits:     10,
			FQueuePeriodMS:    5_000,
			FFetchTimeoutMS:   30_000,
			FNetworkKey:       "_",
		},
		FAddress: &config.SAddress{
			FExternal: testutils.TgAddrs[2],
			FInternal: testutils.TgAddrs[3],
		},
		FFriends: map[string]string{
			"Alice": asymmetric.NewPrivKey().GetPubKey().ToString(),
		},
		FEndpoints: []string{
			"127.0.0.1:9522",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	scheme1, _ := hybrid.NewScheme(asymmetric.NewPrivKey(), hybrid.CMessageHeadSize+1)
	if err := NewApp(cfg, scheme1, ".").Run(ctx); err == nil {
		t.Fatal("success run app with invalid message size")
	}

	scheme, _ := hybrid.NewScheme(asymmetric.NewPrivKey(), cfg.GetSettings().GetMessageSizeBytes())
	app := NewApp(cfg, scheme, ".")

	doneRun1 := make(chan struct{})
	go func() {
		defer close(doneRun1)
		if err := app.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	}()

	client := client.NewClient(
		testutils.TgAddrs[3],
		"",
		&http.Client{Timeout: time.Minute},
	)

	err1 := testutils_gopeer.TryN(
		50,
		10*time.Millisecond,
		func() error {
			err := client.GetIndex(context.Background())
			return err
		},
	)
	if err1 != nil {
		t.Fatal(err1)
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
