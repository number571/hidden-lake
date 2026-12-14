package tor

const (
	errPrefix = "pkg/network/adapters/tor = "
)

type SError struct {
	str string
}

func (err *SError) Error() string {
	return errPrefix + err.str
}

var (
	ErrRunning            = &SError{"adapter running"}
	ErrNoConnections      = &SError{"no connections"}
	ErrBroadcast          = &SError{"broadcast message"}
	ErrReceiveMessage     = &SError{"receive message"}
	ErrInvalidMessageSize = &SError{"invalid message size"}
	ErrNotInitialized     = &SError{"not initialized"}
)
