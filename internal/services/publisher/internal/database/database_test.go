package database

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"
)

const (
	tcBody = "hello, world!"
	tcPath = "database.db"
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestDatabase(t *testing.T) {
	t.Parallel()

	_ = os.RemoveAll(tcPath)
	defer func() { _ = os.RemoveAll(tcPath) }()

	db, err := NewKeyValueDB(tcPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	friend := "friend"

	timeNow := time.Now()
	msg := dto.NewMessage(
		dto.NewMessageHead(dto.CSendingState, dto.NewMessageUID()),
		dto.NewMessageBody([]byte(tcBody), timeNow),
	)

	if _, err := db.Push(friend, msg); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Push(friend, msg); err == nil {
		t.Fatal("success push duplicated message")
	}

	size := db.Size(friend)
	if size != 1 {
		t.Fatal("size != 1")
	}

	loadMsg, err := db.LoadByEnum(friend, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.LoadByEnum(friend, 1); err == nil {
		t.Fatal("success load message with undefined nid")
	}

	if loadMsg.GetHead().GetState() != dto.CSendingState {
		t.Fatal("!msgs[0].IsIncoming()")
	}
	if !bytes.Equal(loadMsg.GetBody().GetData(), []byte(tcBody)) {
		t.Fatal("!bytes.Equal(msgs[0].GetMessage(), []byte(tcBody))")
	}
	if loadMsg.GetBody().GetTimestamp() != timeNow.Format(time.DateTime) {
		t.Fatal("msgs[0].GetTimestamp() != timeNow.Format(time.DateTime)")
	}

	nid, loadMsg2, err := db.LoadByUID(friend, msg.GetHead().GetUID())
	if err != nil {
		t.Fatal(err)
	}
	if nid != 0 {
		t.Fatal("nid invalid")
	}
	if _, _, err := db.LoadByUID(friend, dto.NewMessageUID()); err == nil {
		t.Fatal("success load message with undefined uid")
	}

	if loadMsg2.GetHead().GetState() != dto.CSendingState {
		t.Fatal("!msgs[0].IsIncoming()")
	}
	if !bytes.Equal(loadMsg2.GetBody().GetData(), []byte(tcBody)) {
		t.Fatal("!bytes.Equal(msgs[0].GetMessage(), []byte(tcBody))")
	}
	if loadMsg2.GetBody().GetTimestamp() != timeNow.Format(time.DateTime) {
		t.Fatal("msgs[0].GetTimestamp() != timeNow.Format(time.DateTime)")
	}

	if err := db.Recv(friend, msg.GetHead().GetUID()); err != nil {
		t.Fatal(err)
	}
	if err := db.Recv(friend, msg.GetHead().GetUID()); err != nil {
		// double recv = pass
		t.Fatal(err)
	}
	if m, err := db.LoadByEnum(friend, 0); err != nil || m.GetHead().GetState() != dto.CDeliveredState {
		t.Fatal("got invalid message state")
	}

	msg2 := dto.NewMessage(
		dto.NewMessageHead(dto.CIncomingState, dto.NewMessageUID()),
		dto.NewMessageBody([]byte(tcBody), timeNow),
	)
	if _, err := db.Push(friend, msg2); err != nil {
		t.Fatal(err)
	}
	if err := db.Recv(friend, msg2.GetHead().GetUID()); err == nil {
		t.Fatal("success recv message for incoming state")
	}
}
