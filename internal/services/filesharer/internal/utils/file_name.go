package utils

import (
	"path/filepath"
	"strings"

	"github.com/number571/hidden-lake/internal/utils/chars"
)

func FileNameIsInvalid(pFilename string) bool {
	switch {
	case pFilename == "", pFilename == ".", pFilename == "..":
		return true
	case strings.HasPrefix(pFilename, "~"):
		return true
	case chars.HasNotGraphicCharacters(pFilename):
		return true
	case pFilename != filepath.Base(pFilename):
		return true
	}
	return false
}
