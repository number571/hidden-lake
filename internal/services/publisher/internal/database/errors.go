package database

const (
	errPrefix = "internal/services/publisher/internal/database = "
)

type SError struct {
	str string
}

func (err *SError) Error() string {
	return errPrefix + err.str
}

var (
	ErrLoadMessage     = &SError{"load message"}
	ErrExistMessage    = &SError{"exist message"}
	ErrGetMessage      = &SError{"get message"}
	ErrGetIndexMessage = &SError{"get index message"}
	ErrInvalidUID      = &SError{"invalid uid"}
	ErrSetMessage      = &SError{"set message"}
	ErrInvalidState    = &SError{"invalid state"}
	ErrSetSizeMessage  = &SError{"set size message"}
	ErrCloseDB         = &SError{"close db"}
	ErrCreateDB        = &SError{"create db"}
	ErrNotFoundMessage = &SError{"not found message"}
)
