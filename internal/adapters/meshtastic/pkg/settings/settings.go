package settings

import (
	"fmt"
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
	CAppDescription = "adapts HL traffic over Meshtastic/LoRa radio communication"
)

const (
	CPathYML = CAppShortName + ".yml"
	CPathDB  = CAppShortName + ".db"
)

func GetExternalAddress() string {
	const defaultChannel = 0

	defaultPort := "_"
	pmap := map[string]string{
		"windows": "COM3",
		"darwin":  "/dev/cu.usbserial-0001",
		"linux":   "/dev/ttyUSB0",
	}

	if v, ok := pmap[runtime.GOOS]; ok {
		defaultPort = v
	}

	return fmt.Sprintf("%s@%d", defaultPort, defaultChannel)
}
