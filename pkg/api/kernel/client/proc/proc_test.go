package proc

import (
	"testing"

	"github.com/number571/go-peer/pkg/crypto/asymmetric"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/scheme"
)

func TestFriendsMapToList(t *testing.T) {
	t.Parallel()

	sortList := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}
	fMap := make(map[string]scheme.IParticipantKey, len(sortList))
	for _, v := range sortList {
		fMap[v] = scheme.NewParticipantKey(scheme.CHybridScheme, asymmetric.NewPrivKey().GetPubKey())
	}

	list := FriendsMapToList(fMap)
	if len(list) != 10 {
		t.Fatal("len(list) != 10")
	}

	for i := range list {
		if list[i][0] != sortList[i] {
			t.Fatal("sort failed")
		}
	}
}
