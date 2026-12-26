package settings

import (
	"strings"

	"github.com/number571/hidden-lake/internal/services"
	"github.com/number571/hidden-lake/pkg/api/services/filesharer/client/dto"
)

var (
	gAppShortNameFMT = strings.ToUpper(CAppShortName)
)

func GetAppShortNameFMT() string {
	return gAppShortNameFMT
}

const (
	CAppShortName = services.CServiceShortName + "-" + CAppServiceName
	CAppFullName  = services.CServiceDomainName + "=" + CAppServiceName
)

const (
	CAppServiceName = "filesharer"
	CAppDescription = "view storage and download files"
)

const (
	CPathYML = CAppShortName + ".yml"
	CPathSTG = CAppShortName + ".stg"
	CPathTMP = CAppShortName + "-%s.tmp"
)

const (
	CPathSharingSTG       = CPathSTG + "/sharing"
	CPathPrivateSTG       = CPathSTG + "/private"
	CPathSharingPublicSTG = CPathSharingSTG + "/public"
)

const (
	CDefaultInternalAddress = "127.0.0.1:9541"
	CDefaultExternalAddress = "127.0.0.1:9542"
)

const (
	CDefaultPagesLimit = 999 // count
	CDefaultPageOffset = 3   // count
	CDefaultRetryNum   = 2   // count
)

const (
	CInfoPath = "/info"
	CListPath = "/list"
	CLoadPath = "/load"
)

const (
	CHandleIndexPath          = "/api/index"
	CHandleRemoteListPath     = "/api/remote/list"
	CHandleRemoteListProcPath = "/api/remote/list/proc"
	CHandleRemoteFilePath     = "/api/remote/file"
	CHandleRemoteFileProcPath = "/api/remote/file/proc"
	CHandleRemoteFileInfoPath = "/api/remote/file/info"
	CHandleLocalListPath      = "/api/local/list"
	CHandleLocalFilePath      = "/api/local/file"
	CHandleLocalFileInfoPath  = "/api/local/file/info"
)

const (
	CHeaderFileHashOnLoad   = "F-H"
	CHeaderPagesCountOnList = "P-C"
	CTrimHashSizeOnLoad     = 16                // in hex encode
	CTrimHashSizeOnInfo     = dto.CTrimHashSize // in hex encode
)

const (
	CHeaderInProcess  = "Hls-Filesharer-In-Process"
	CHeaderPagesCount = "Hls-Filesharer-Pages-Count"
)

const (
	CHeaderProcessModeY = "+" // default
	CHeaderProcessModeN = "-"
)
