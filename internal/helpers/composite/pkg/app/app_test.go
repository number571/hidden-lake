package app

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/number571/go-peer/pkg/types"
	hla_tcp_settings "github.com/number571/hidden-lake/internal/adapters/tcp/pkg/settings"
	"github.com/number571/hidden-lake/internal/helpers/composite/pkg/app/config"
	hlc_settings "github.com/number571/hidden-lake/internal/helpers/composite/pkg/settings"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
	hls_filesharer_settings "github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	hls_notifier_settings "github.com/number571/hidden-lake/internal/services/notifier/pkg/settings"
	hls_publisher_settings "github.com/number571/hidden-lake/internal/services/publisher/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/flag"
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
	tcTestdataPath     = "./testdata/"
	tcPathConfigHLC    = hlc_settings.CPathYML
	tcPathConfigHLS    = hlk_settings.CPathYML
	tcPathConfigHLM    = hls_notifier_settings.CPathYML
	tcPathConfigHLP    = hls_publisher_settings.CPathYML
	tcPathConfigHLF    = hls_filesharer_settings.CPathYML
	tcPathConfigHLAtcp = hla_tcp_settings.CPathYML
	tcPathKeyHLS       = hlk_settings.CPathKey
	tcPathPubKeyHLS    = hlk_settings.CPathPubKey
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
	_ = os.RemoveAll(prefixPath + tcPathConfigHLC)
	_ = os.RemoveAll(prefixPath + tcPathConfigHLS)
	_ = os.RemoveAll(prefixPath + tcPathConfigHLP)
	_ = os.RemoveAll(prefixPath + tcPathConfigHLF)
	_ = os.RemoveAll(prefixPath + tcPathConfigHLM)
	_ = os.RemoveAll(prefixPath + tcPathConfigHLAtcp)
	_ = os.RemoveAll(prefixPath + tcPathKeyHLS)
	_ = os.RemoveAll(prefixPath + tcPathPubKeyHLS)
}

type tsRunner struct{}

func (p *tsRunner) Run(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestApp(t *testing.T) {
	t.Parallel()

	testDeleteFiles("./")
	defer testDeleteFiles("./")

	// Run application
	cfg, err := config.BuildConfig(tcPathConfigHLC, &config.SConfig{
		FApplications: []string{"test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := config.BuildConfig(tcPathConfigHLC, &config.SConfig{FApplications: []string{"test"}}); err == nil {
		t.Fatal("success build with alredy exists config")
	}

	app := NewApp(cfg, []types.IRunner{&tsRunner{}})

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
}

func TestInitApp(t *testing.T) {
	t.Parallel()

	testDeleteFiles(tcTestdataPath)
	defer testDeleteFiles(tcTestdataPath)

	if _, err := InitApp([]string{"--path", tcTestdataPath}, tgFlags); err != nil {
		t.Fatal(err)
	}

	if _, err := InitApp([]string{"--path", tcTestdataPath + "/all_services"}, tgFlags); err != nil {
		t.Fatal(err)
	}

	if _, err := InitApp([]string{"--path", tcTestdataPath + "/failed/1"}, tgFlags); err == nil {
		t.Fatal("success init app with failed configs (1)")
	}
	if _, err := InitApp([]string{"--path", tcTestdataPath + "/failed/2"}, tgFlags); err == nil {
		t.Fatal("success init app with failed configs (2)")
	}
	if _, err := InitApp([]string{"--path", tcTestdataPath + "/failed/3"}, tgFlags); err == nil {
		t.Fatal("success init app with failed configs (3)")
	}
	if _, err := InitApp([]string{"--path", tcTestdataPath + "/failed/4"}, tgFlags); err == nil {
		t.Fatal("success init app with failed configs (4)")
	}
}
