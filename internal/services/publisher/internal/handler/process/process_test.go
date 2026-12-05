package process

import "testing"

func TestPublishProcessManager(t *testing.T) {
	t.Parallel()

	m := NewPublishProcessManager()
	k := "key"

	if ok := m.TryLock(k); !ok {
		t.Fatal("try lock failed")
	}
	if ok := m.TryLock(k); ok {
		t.Fatal("success try lock with already exist lock")
	}

	if ok := m.Unlock(k); !ok {
		t.Fatal("unlock failed")
	}
	if ok := m.Unlock(k); ok {
		t.Fatal("success unlock without exist lock")
	}

	if ok := m.TryLock(k); !ok {
		t.Fatal("try lock failed (2)")
	}
	if ok := m.Unlock(k); !ok {
		t.Fatal("unlock failed (2)")
	}
}
