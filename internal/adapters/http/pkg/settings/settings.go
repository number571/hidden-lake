package settings

import (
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
	CAppAdapterName = "http"
	CAppDescription = "adapts HL traffic over HTTP protocol"
)

const (
	CPathYML = CAppShortName + ".yml"
	CPathDB  = CAppShortName + ".db"
)

const (
	CHandleIndexPath          = "/api/index"
	CHandleNetworkOnlinePath  = "/api/network/online"
	CHandleConfigSettingsPath = "/api/config/settings"
	CHandleConfigConnectsPath = "/api/config/connects"
)

const (
	CHandleAdapterProducePath = "/adapter/produce"
	CHandleAdapterConsumePath = "/adapter/consume"
)
