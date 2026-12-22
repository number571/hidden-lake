package dto

const (
	errPrefix = "pkg/api/services/publisher/client/dto = "
)

type SError struct {
	str string
}

func (err *SError) Error() string {
	return errPrefix + err.str
}

var (
	ErrUnknownType        = &SError{"unknown type"}
	ErrUnknownState       = &SError{"unknown state"}
	ErrTimestampNull      = &SError{"timestamp null"}
	ErrUIDSize            = &SError{"uid size"}
	ErrHasNotGraphicChars = &SError{"has not graphic chars"}
)
