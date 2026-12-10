package main

import (
	"log"
	"net"

	"github.com/anacrolix/dht/v2"
	peer_store "github.com/anacrolix/dht/v2/peer-store"
)

func main() {
	conn, err := net.ListenPacket("udp4", "0.0.0.0:6881")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = conn.Close() }()

	cfg := dht.NewDefaultServerConfig()
	cfg.Conn = conn
	cfg.NoSecurity = true
	cfg.PeerStore = &peer_store.InMemory{}
	cfg.StartingNodes = func() ([]dht.Addr, error) { return nil, nil }

	srv, err := dht.NewServer(cfg)
	if err != nil {
		log.Fatal(err) //nolint:gocritic
	}
	defer srv.Close()

	log.Printf("[BOOTSTRAP] %s", conn.LocalAddr())
	select {}
}
