package settings

import (
	"runtime"
	"strings"

	"github.com/number571/hidden-lake/internal/adapters"
)

var (
	gAppShortNameFMT = strings.ToUpper(CAppShortName)
)

func GetAppShortNameFMT(suf ...string) string {
	return gAppShortNameFMT + strings.Join(suf, "")
}

const (
	CAppShortName = adapters.CAdapterShortName + "-" + CAppAdapterName
	CAppFullName  = adapters.CAdapterFullName + "=" + CAppAdapterName
)

const (
	CAppAdapterName = "meshtastic"
	CAppDescription = "adapts HL traffic over Meshtastic/LoRa protocol"
)

const (
	CPathYML = CAppShortName + ".yml"
	CPathDB  = CAppShortName + ".db"

	// indirect paths (internal/utils/runner/script)
	CPathPy   = CAppShortName + ".py"
	CPathVenv = CAppShortName + ".venv"
	CPathTxt  = CAppShortName + ".txt"
)

func GetExternalAddress() string {
	switch runtime.GOOS {
	case "windows":
		return "COM3@0"
	case "darwin":
		return "/dev/cu.usbserial-0001@0"
	case "linux":
		return "/dev/ttyUSB0@0"
	}
	return "_@0"
}
