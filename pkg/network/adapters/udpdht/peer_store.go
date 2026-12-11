package udpdht

import (
	"context"
	"sync"
	"time"

	"github.com/anacrolix/dht/v2/krpc"
	peer_store "github.com/anacrolix/dht/v2/peer-store"
	"github.com/anacrolix/torrent/metainfo"
)

var (
	_ peer_store.Interface = &sTTLPeerStore{}
)

type peerEntry struct {
	addr      krpc.NodeAddr
	expiresAt time.Time
}

type sTTLPeerStore struct {
	mu            sync.RWMutex
	peers         map[metainfo.Hash]map[string]peerEntry
	ttl           time.Duration
	cleanupPeriod time.Duration
}

func newTTLPeerStore(ttl, cleanupPeriod time.Duration) *sTTLPeerStore {
	p := &sTTLPeerStore{
		peers:         make(map[metainfo.Hash]map[string]peerEntry, 128),
		ttl:           ttl,
		cleanupPeriod: cleanupPeriod,
	}
	return p
}

func (p *sTTLPeerStore) Run(pCtx context.Context) error {
	ticker := time.NewTicker(p.cleanupPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-pCtx.Done():
			return nil
		case now := <-ticker.C:
			p.evictExpired(now)
		}
	}
}

func (p *sTTLPeerStore) AddPeer(infoHash metainfo.Hash, peer krpc.NodeAddr) {
	p.mu.Lock()
	defer p.mu.Unlock()

	bucket, ok := p.peers[infoHash]
	if !ok {
		bucket = make(map[string]peerEntry, 128)
		p.peers[infoHash] = bucket
	}

	key := peer.String()
	bucket[key] = peerEntry{
		addr:      peer,
		expiresAt: time.Now().Add(p.ttl),
	}
}

func (p *sTTLPeerStore) GetPeers(infoHash metainfo.Hash) []krpc.NodeAddr {
	now := time.Now()

	p.mu.RLock()
	defer p.mu.RUnlock()

	bucket, ok := p.peers[infoHash]
	if !ok || len(bucket) == 0 {
		return nil
	}

	res := make([]krpc.NodeAddr, 0, len(bucket))
	for _, entry := range bucket {
		if now.Before(entry.expiresAt) {
			res = append(res, entry.addr)
		}
	}

	return res
}

func (p *sTTLPeerStore) evictExpired(now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for infoHash, bucket := range p.peers {
		for key, entry := range bucket {
			if !now.Before(entry.expiresAt) {
				delete(bucket, key)
			}
		}
		if len(bucket) == 0 {
			delete(p.peers, infoHash)
		}
	}
}
