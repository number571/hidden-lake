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
	CAppAdapterName = "tor"
	CAppDescription = "adapts HL traffic over Tor network"
)

const (
	CPathYML   = CAppShortName + ".yml"
	CPathDB    = CAppShortName + ".db"
	CPathDir   = CAppShortName + ".dir"
	CPathKey   = CAppShortName + ".key"
	CPathKeyID = CPathKey + ".id"
)
