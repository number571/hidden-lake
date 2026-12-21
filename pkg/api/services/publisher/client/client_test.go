package client

import (
	"net/http"
	"testing"

	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestOption(t *testing.T) {
	t.Parallel()

	_ = NewClient("", "", &http.Client{}, WithPublic(false), WithRemoteType(dto.CRemoteDisabled))
}
