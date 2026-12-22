package app

const (
	errPrefix = "internal/adapters/tor/pkg/app = "
)

type SError struct {
	str string
}

func (err *SError) Error() string {
	return errPrefix + err.str
}

var (
	ErrRunning           = &SError{"app running"}
	ErrService           = &SError{"service"}
	ErrClose             = &SError{"close"}
	ErrInitDB            = &SError{"init database"}
	ErrExist             = &SError{"exist"}
	ErrInitConfig        = &SError{"init config"}
	ErrLoadPrivateKey    = &SError{"load private key"}
	ErrSetBuild          = &SError{"set build"}
	ErrLoadEnv           = &SError{"load env"}
	ErrMkdirPath         = &SError{"mkdir path"}
	ErrInvalidPrivateKey = &SError{"invalid private key"}
)
