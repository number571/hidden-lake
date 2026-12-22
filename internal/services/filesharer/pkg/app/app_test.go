package app

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/number571/hidden-lake/internal/services/filesharer/pkg/app/config"
	pkg_settings "github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/flag"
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
	).Build()
)

const (
	tcTestdataPath = "./testdata/"
	tcPathConfig   = pkg_settings.CPathYML
	tcPathStorage  = pkg_settings.CPathSTG
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func testDeleteFiles(prefixPath string) {
	_ = os.RemoveAll(prefixPath + tcPathStorage)
	_ = os.RemoveAll(prefixPath + tcPathConfig)
}

func TestApp(t *testing.T) {
	t.Parallel()

	testDeleteFiles("./")
	defer testDeleteFiles("./")

	// Run application
	cfg, err := config.BuildConfig(tcPathConfig, &config.SConfig{
		FSettings: &config.SConfigSettings{
			FPageOffset: 10,
		},
		FAddress: &config.SAddress{
			FInternal: testutils.TgAddrs[32],
			FExternal: testutils.TgAddrs[29],
		},
		FConnection: "test_connection",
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
	_ = os.Remove(tcPathConfig)

	cfg2, err := config.BuildConfig(tcPathConfig, &config.SConfig{
		FSettings: &config.SConfigSettings{
			FPageOffset: 10,
		},
		FAddress:    &config.SAddress{},
		FConnection: "127.0.0.1:9999",
	})
	if err != nil {
		t.Fatal(err)
	}

	app2 := NewApp(cfg2, ".")

	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()

	doneRun3 := make(chan struct{})
	go func() {
		defer close(doneRun3)
		if err := app2.Run(ctx2); err != nil && !errors.Is(err, context.Canceled) {
			t.Error(err)
		}
	}()

	time.Sleep(100 * time.Millisecond)
	cancel2()
	<-doneRun3
}

func TestInitApp(t *testing.T) {
	t.Parallel()

	testDeleteFiles(tcTestdataPath)
	defer testDeleteFiles(tcTestdataPath)

	if _, err := InitApp([]string{"--path", tcTestdataPath}, tgFlags); err != nil {
		t.Fatal(err)
	}
	if _, err := InitApp([]string{"--path", tcTestdataPath + "failed"}, tgFlags); err == nil {
		t.Fatal("success init app with invalid config")
	}
}
