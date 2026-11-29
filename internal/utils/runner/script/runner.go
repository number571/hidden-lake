package script

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
)

var (
	CPathYMLTemplate  = "%s.yml"
	CPathDBTemplate   = "%s.db"
	CPathPyTemplate   = "%s.py"
	CPathVenvTemplate = "%s.venv"
	CPathTxtTemplate  = "%s.txt"
)

type sScriptRunner struct {
	fPath             string
	fName             string
	fDevPath          string
	fRequirementsBody string
	fScriptTemplate   string
	fServiceAddr      sServiceAddr
	fCloserFunc       func() error
}

type sServiceAddr struct {
	fInput string
	fOuput atomic.Value
}

func NewScriptRunner(
	pDevPath string,
	pRequirementsBody string,
	pScriptTemplate string,
) IScriptRunner {
	return &sScriptRunner{
		fPath:             ".",
		fName:             "_script_adapter_",
		fDevPath:          pDevPath,
		fRequirementsBody: pRequirementsBody,
		fScriptTemplate:   pScriptTemplate,
		fServiceAddr: sServiceAddr{
			fOuput: func() atomic.Value {
				v := atomic.Value{}
				v.Store("")
				return v
			}(),
		},
	}
}

func (p *sScriptRunner) Run(pCtx context.Context) error {
	ctx, cancel := context.WithCancel(pCtx)
	defer cancel()

	if err := p.createPythonVenv(ctx); err != nil {
		return errors.Join(ErrCreatePythonVenv, err)
	}
	if err := p.installPythonRequirements(ctx); err != nil {
		return errors.Join(ErrInstallRequirements, err)
	}
	if err := p.runPythonScript(ctx); err != nil {
		return errors.Join(ErrRunning, err)
	}

	return p.closePythonScript()
}

func (p *sScriptRunner) GetServiceAddr() string {
	return p.fServiceAddr.fOuput.Load().(string)
}

func (p *sScriptRunner) WithPath(pPath string) IScriptRunner {
	p.fPath = pPath
	return p
}

func (p *sScriptRunner) WithName(pName string) IScriptRunner {
	p.fName = pName
	return p
}

func (p *sScriptRunner) WithAddr(pAddr string) IScriptRunner {
	p.fServiceAddr.fInput = pAddr
	return p
}

func (p *sScriptRunner) WithCloser(pCloser func() error) IScriptRunner {
	p.fCloserFunc = pCloser
	return p
}

func (p *sScriptRunner) createPythonVenv(pCtx context.Context) error {
	venvPath := filepath.Join(p.fPath, fmt.Sprintf(CPathVenvTemplate, p.fName))
	if _, err := os.Stat(venvPath); !os.IsNotExist(err) {
		return nil
	}

	cmd := exec.CommandContext(pCtx, "python", "-m", "venv", venvPath) // nolint:gosec
	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}

func (p *sScriptRunner) installPythonRequirements(pCtx context.Context) error {
	venvPath := filepath.Join(p.fPath, fmt.Sprintf(CPathVenvTemplate, p.fName))
	requirementsPath := filepath.Join(p.fPath, fmt.Sprintf(CPathTxtTemplate, p.fName))

	if _, err := os.Stat(venvPath); os.IsNotExist(err) {
		return err
	}
	if _, err := os.Stat(requirementsPath); os.IsNotExist(err) {
		if err := os.WriteFile(requirementsPath, []byte(p.fRequirementsBody), 0600); err != nil {
			return err
		}
	}

	var pipBin string
	if runtime.GOOS == "windows" {
		pipBin = filepath.Join(venvPath, "Scripts/pip.exe")
	} else {
		pipBin = filepath.Join(venvPath, "bin/pip")
	}

	cmd := exec.CommandContext(pCtx, pipBin, "install", "-r", requirementsPath) // nolint:gosec
	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}

func (p *sScriptRunner) runPythonScript(pCtx context.Context) error {
	venvPath := filepath.Join(p.fPath, fmt.Sprintf(CPathVenvTemplate, p.fName))
	scriptPath := filepath.Join(p.fPath, fmt.Sprintf(CPathPyTemplate, p.fName))

	serviceAddr := p.fServiceAddr.fInput
	if serviceAddr == "" {
		port, err := p.getFreePort()
		if err != nil {
			return err
		}
		serviceAddr = fmt.Sprintf("127.0.0.1:%d", port)
	}

	scriptBody := strings.NewReplacer(
		"{{devPath}}", fmt.Sprintf(`"%s"`, p.fDevPath),
		"{{srvAddr}}", fmt.Sprintf(`"%s"`, serviceAddr),
	).Replace(p.fScriptTemplate)

	if err := os.WriteFile(scriptPath, []byte(scriptBody), 0600); err != nil {
		return err
	}

	var pythonPath string
	if runtime.GOOS == "windows" {
		pythonPath = filepath.Join(venvPath, "Scripts/python.exe")
	} else {
		pythonPath = filepath.Join(venvPath, "bin/python")
	}

	p.fServiceAddr.fOuput.Store(fmt.Sprintf("http://%s/", serviceAddr))

	cmd := exec.CommandContext(pCtx, pythonPath, scriptPath) // nolint:gosec
	if err := cmd.Run(); err != nil {
		return err
	}

	return nil
}

func (p *sScriptRunner) closePythonScript() error {
	defer func() { p.fServiceAddr.fOuput.Store("") }()
	if p.fCloserFunc == nil {
		return nil
	}
	return p.fCloserFunc()
}

func (p *sScriptRunner) getFreePort() (uint16, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = listener.Close() }()
	addr := listener.Addr().(*net.TCPAddr)
	return uint16(addr.Port), nil // nolint:gosec
}
