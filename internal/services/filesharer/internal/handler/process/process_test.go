package process

import (
	"fmt"
	"testing"

	"github.com/number571/hidden-lake/pkg/api/services/filesharer/client/dto"
)

func TestDownloadProcessesManager(t *testing.T) {
	t.Parallel()

	m := NewDownloadProcessesManager()
	k := dto.NewDownloadProcessKey("aaa", "111", false)

	if ok := m.TryLock(k, func() {}); !ok {
		t.Fatal("try lock failed")
	}
	if ok := m.TryLock(k, func() {}); ok {
		t.Fatal("success try lock with already exist lock")
	}

	if ok := m.Unlock(k); !ok {
		t.Fatal("unlock failed")
	}
	if ok := m.Unlock(k); ok {
		t.Fatal("success unlock with already exist unlock")
	}

	const num = 5

	for i := range num {
		k := dto.NewDownloadProcessKey(fmt.Sprintf("%d", i), fmt.Sprintf("%d", i*10), false) //nolint:perfsprint
		if ok := m.TryLock(k, func() {}); !ok {
			t.Fatalf("try lock failed (%d)", i)
		}
		if ok := m.Update(k, [2]uint64{1, 2}); !ok {
			t.Fatalf("update failed (%d)", i)
		}
	}

	if len(m.GetKeys()) != num {
		t.Fatal("length invalid")
	}

	k1 := dto.NewDownloadProcessKey(fmt.Sprintf("%d", num-1), fmt.Sprintf("%d", (num-1)*10), false) //nolint:perfsprint
	p, ok := m.Get(k1)
	if !ok {
		t.Fatal("get process")
	}
	if p.GetIncIndex() != num {
		t.Fatal("invalid incindex")
	}

	k2 := dto.NewDownloadProcessKey(fmt.Sprintf("%d", 1111), fmt.Sprintf("%d", 1111), false) //nolint:perfsprint
	if _, ok := m.Get(k2); ok {
		t.Fatal("success get undefined process")
	}
	if ok := m.Update(k, [2]uint64{1, 2}); ok {
		t.Fatal("success update undefined process")
	}

	for i := range num {
		k := dto.NewDownloadProcessKey(fmt.Sprintf("%d", i), fmt.Sprintf("%d", i*10), false) //nolint:perfsprint
		if ok := m.Unlock(k); !ok {
			t.Fatalf("unlock failed (%d)", i)
		}
	}
}
