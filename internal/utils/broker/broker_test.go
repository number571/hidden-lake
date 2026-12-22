package broker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func TestMessageBroker(t *testing.T) {
	t.Parallel()

	chanSize := uint64(256)
	subLimit := uint64(32)

	msgBroker := NewDataBroker(chanSize, subLimit)

	if err := msgBroker.Register("consumer_id"); err != nil {
		t.Fatal(err)
	}
	if err := msgBroker.Register("consumer_id"); err != nil {
		t.Fatal(err)
	}

	msg := "hello, world"
	msgBroker.Produce(msg)

	if msgBroker.CountSubscribers() != 1 {
		t.Fatal("count subscribers != 1")
	}

	ctx := context.Background()
	x, err := msgBroker.Consume(ctx, "consumer_id")
	if err != nil {
		t.Fatal(err)
	}
	if x.(string) != msg {
		t.Fatal("x != msg")
	}

	// При переполнении канал закрывается и удаляется из fSubChans -> ErrNotRegistered
	newMsg := "new_message"
	for range chanSize + 1 {
		msgBroker.Produce(newMsg)
	}
	if _, err := msgBroker.Consume(ctx, "consumer_id"); !errors.Is(err, ErrNotRegistered) {
		t.Fatalf("expected ErrNotRegistered from evicted consumer, got: %v", err)
	}
	if msgBroker.CountSubscribers() != 0 {
		t.Fatal("count subscribers != 0")
	}

	// update channel
	if err := msgBroker.Register("consumer_id"); err != nil {
		t.Fatal(err)
	}

	msgBroker.Produce(newMsg)

	x1, err := msgBroker.Consume(ctx, "consumer_id")
	if err != nil {
		t.Fatal(err)
	}
	if x1.(string) != newMsg {
		t.Fatal("x1 != newMsg")
	}

	for i := range subLimit - 1 {
		if err := msgBroker.Register(fmt.Sprintf("%d", i)); err != nil { //nolint: perfsprint
			t.Fatal(err)
		}
	}
	if err := msgBroker.Register("9999"); !errors.Is(err, ErrLimitSubscribers) { //nolint: perfsprint
		t.Fatal("expected ErrLimitSubscribers with overflow subscribes")
	}
}

func TestMessageBrokerEdgeCases(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	b := NewDataBroker(2, 2)
	impl := b.(*sDataBroker)

	// 1. Consume для незарегистрированного ID -> ErrNotRegistered
	if _, err := b.Consume(ctx, "unknown"); !errors.Is(err, ErrNotRegistered) {
		t.Fatalf("expected ErrNotRegistered, got: %v", err)
	}

	// 2. Отмена контекста во время ожидания -> context.Canceled
	if err := b.Register("sub1"); err != nil {
		t.Fatal(err)
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := b.Consume(cancelCtx, "sub1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got: %v", err)
	}

	// 3. Значение отсутствует в кэше (ErrValueNotFound)
	impl.fMutex.Lock()
	impl.fSubChans["sub1"].ch <- "missing_cache_key"
	impl.fMutex.Unlock()

	if _, err := b.Consume(ctx, "sub1"); !errors.Is(err, ErrValueNotFound) {
		t.Fatalf("expected ErrValueNotFound, got: %v", err)
	}

	// 4. Канал закрыт во время ожидания в Consume (ErrChannelClosed)
	if err := b.Register("sub_closed_ch"); err != nil {
		t.Fatal(err)
	}
	impl.fMutex.Lock()
	ch := impl.fSubChans["sub_closed_ch"].ch
	delete(impl.fSubChans, "sub_closed_ch")
	impl.fMutex.Unlock()
	close(ch)

	if _, err := b.Consume(ctx, "sub_closed_ch"); !errors.Is(err, ErrNotRegistered) {
		t.Fatalf("expected ErrNotRegistered, got: %v", err)
	}

	// Проверка ветки !open внутри select в Consume (когда канал закрывается уже после getSubChannel)
	if err := b.Register("sub_race_close"); err != nil {
		t.Fatal(err)
	}
	errCh := make(chan error, 1)
	go func() {
		_, err := b.Consume(ctx, "sub_race_close")
		errCh <- err
	}()
	time.Sleep(20 * time.Millisecond)
	if err := b.(io.Closer).Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-errCh; !errors.Is(err, ErrChannelClosed) {
		t.Fatalf("expected ErrChannelClosed during active Consume, got: %v", err)
	}

	// 5. Вытеснение устаревшего подписчика (evictStaleLocked) при достижении лимита
	bEvict := NewDataBroker(2, 1)
	if err := bEvict.Register("stale_sub"); err != nil {
		t.Fatal(err)
	}
	implEvict := bEvict.(*sDataBroker)
	implEvict.fMutex.Lock()
	implEvict.fSubChans["stale_sub"].lastAccess = time.Now().Add(-2 * time.Minute)
	implEvict.fMutex.Unlock()

	if err := bEvict.Register("fresh_sub"); err != nil {
		t.Fatalf("expected stale_sub to be evicted, got: %v", err)
	}
	if bEvict.CountSubscribers() != 1 {
		t.Fatalf("expected 1 subscriber after eviction, got %d", bEvict.CountSubscribers())
	}

	// 6. Закрытие брокера (Close) и повторный вызов Close
	closer, ok := b.(io.Closer)
	if !ok {
		t.Fatal("broker does not implement io.Closer")
	}
	if err := closer.Close(); err != nil {
		t.Fatalf("unexpected error on Close: %v", err)
	}
	if err := closer.Close(); err != nil {
		t.Fatalf("unexpected error on second Close: %v", err)
	}

	// Операции после Close
	if err := b.Register("after_close"); !errors.Is(err, ErrChannelClosed) {
		t.Fatalf("expected ErrChannelClosed on Register after Close, got: %v", err)
	}
	b.Produce("ignored_after_close")
	if _, err := b.Consume(ctx, "sub1"); !errors.Is(err, ErrNotRegistered) {
		t.Fatalf("expected ErrNotRegistered on Consume after Close, got: %v", err)
	}
}
