package script

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/settings"
)

func TestRunner(t *testing.T) {
	t.Parallel()

	defer func() { testRemoveFiles(".") }()

	runner := NewScriptRunner("", "", "")
	_runner := runner.(*sScriptRunner)

	if _, err := _runner.getFreePort(); err != nil {
		t.Fatal(err)
	}

	_runner.WithCloser(func() error { return errors.New("some error") }) //nolint:err113

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := _runner.createPythonVenv(ctx); err == nil {
		t.Fatal("success create python venv with closed context")
	}
	if err := _runner.installPythonRequirements(ctx); err == nil {
		t.Fatal("success install python requirements with closed context")
	}
	if err := _runner.runPythonScript(ctx); err == nil {
		t.Fatal("success run python script with closed context")
	}
	if err := _runner.closePythonScript(); err == nil {
		t.Fatal("success close python script with undefined service")
	}
	if err := _runner.closePythonScript(); err == nil {
		t.Fatal("success close not exist python script")
	}
}

func testRemoveFiles(pPath string) {
	_ = os.Remove(filepath.Join(pPath, settings.CPathTxt))
	_ = os.Remove(filepath.Join(pPath, settings.CPathPy))
	_ = os.RemoveAll(filepath.Join(pPath, settings.CPathVenv))
}
