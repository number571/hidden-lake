package broker

import (
	"context"
	"sync"
	"time"

	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/storage/cache"
)

var (
	_ IDataBroker = &sDataBroker{}
)

type subEntry struct {
	ch         chan string
	lastAccess time.Time
}

type sDataBroker struct {
	fMutex    *sync.RWMutex
	fClosed   bool
	fChanSize uint64
	fSubLimit uint64
	fSubChans map[string]*subEntry
	fCache    cache.ICache
}

func NewDataBroker(pChanSize, pSubLimit uint64) IDataBroker {
	return &sDataBroker{
		fMutex:    &sync.RWMutex{},
		fChanSize: pChanSize,
		fSubLimit: pSubLimit,
		fSubChans: make(map[string]*subEntry, pSubLimit),
		fCache:    cache.NewLRUCache(pChanSize * 2),
	}
}

func (p *sDataBroker) Register(pID string) error {
	p.fMutex.Lock()
	defer p.fMutex.Unlock()

	if p.fClosed {
		return ErrChannelClosed
	}

	now := time.Now()
	if sub, ok := p.fSubChans[pID]; ok {
		sub.lastAccess = now
		return nil
	}

	if uint64(len(p.fSubChans)) >= p.fSubLimit {
		p.evictStaleLocked(now, time.Minute)
	}
	if uint64(len(p.fSubChans)) >= p.fSubLimit {
		return ErrLimitSubscribers
	}

	p.fSubChans[pID] = &subEntry{
		ch:         make(chan string, p.fChanSize),
		lastAccess: now,
	}
	return nil
}

func (p *sDataBroker) Produce(pData interface{}) {
	p.fMutex.Lock()
	defer p.fMutex.Unlock()

	if p.fClosed {
		return
	}

	uniqID := random.NewRandom().GetString(32)
	p.fCache.Set(uniqID, pData)

	for id, sub := range p.fSubChans {
		select {
		case sub.ch <- uniqID:
		default:
			close(sub.ch)
			delete(p.fSubChans, id)
		}
	}
}

func (p *sDataBroker) Consume(pCtx context.Context, pID string) (interface{}, error) {
	ch, ok := p.getSubChannel(pID)
	if !ok {
		return nil, ErrNotRegistered
	}

	select {
	case <-pCtx.Done():
		return nil, pCtx.Err()
	case x, open := <-ch:
		if !open {
			return nil, ErrChannelClosed
		}
		v, ok := p.fCache.Get(x)
		if !ok {
			return nil, ErrValueNotFound
		}
		return v, nil
	}
}

func (p *sDataBroker) Close() error {
	p.fMutex.Lock()
	defer p.fMutex.Unlock()

	if p.fClosed {
		return nil
	}
	p.fClosed = true

	for id, sub := range p.fSubChans {
		close(sub.ch)
		delete(p.fSubChans, id)
	}
	return nil
}

func (p *sDataBroker) CountSubscribers() uint64 {
	p.fMutex.RLock()
	defer p.fMutex.RUnlock()

	return uint64(len(p.fSubChans))
}

func (p *sDataBroker) getSubChannel(pID string) (chan string, bool) {
	p.fMutex.Lock()
	defer p.fMutex.Unlock()

	if p.fClosed {
		return nil, false
	}
	sub, ok := p.fSubChans[pID]
	if !ok {
		return nil, false
	}
	sub.lastAccess = time.Now()
	return sub.ch, true
}

func (p *sDataBroker) evictStaleLocked(now time.Time, ttl time.Duration) {
	for id, sub := range p.fSubChans {
		if now.Sub(sub.lastAccess) > ttl {
			close(sub.ch)
			delete(p.fSubChans, id)
		}
	}
}
