package udpdht

const (
	errPrefix = "pkg/network/adapters/udpdht = "
)

type SError struct {
	str string
}

func (err *SError) Error() string {
	return errPrefix + err.str
}

var (
	ErrRunning                = &SError{"adapter running"}
	ErrBroadcast              = &SError{"broadcast message"}
	ErrReceiveMessage         = &SError{"receive message"}
	ErrInvalidMessageSize     = &SError{"invalid message size"}
	ErrListenerNotInitialized = &SError{"listener not initialized"}
	ErrNoConnections          = &SError{"no connections"}
)
