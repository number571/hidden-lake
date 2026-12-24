package hiddenlake

import (
	_ "embed"
	"regexp"
	"strings"
	"testing"

	"github.com/number571/hidden-lake/build"
)

var (
	//go:embed go.mod
	tgGoMod string
)

func TestHiddenLakeGoMod(t *testing.T) {
	t.Parallel()

	re := regexp.MustCompile(`github\.com/number571/go-peer\s+v\d+\.\d+\.\d+(-.+)?`)
	match := re.FindStringSubmatch(tgGoMod)

	testGoPeerVersion := false // nolint:staticcheck
	if len(match) > 1 && strings.TrimSpace(match[1]) != "" {
		testGoPeerVersion = true
	}

	testVersion := false
	version := build.GetVersion()
	if strings.HasSuffix(version, "~") {
		testVersion = true
	}

	if !testVersion && testGoPeerVersion {
		t.Fatal("prohibited to use a test version of the go-peer in a release version of the hidden-lake")
	}
}
