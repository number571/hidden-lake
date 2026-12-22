package build

import (
	_ "embed"
	"testing"
)

func TestHiddenLakeNetworks(t *testing.T) {
	orig := GetNetworks()
	t.Cleanup(func() {
		_ = SetNetworks(orig)
	})

	network := SNetwork{FCryptoSchemeType: "_"}
	if err := network.validate(); err == nil {
		t.Fatal("success validate with invalid crypto_scheme_type")
	}

	network.FCryptoSchemeType = "symmetric"
	if err := network.validate(); err == nil {
		t.Fatal("success validate with invalid anonymity_alg_type")
	}

	network.FAnonymityAlgType = "qbp"
	if err := network.validate(); err == nil {
		t.Fatal("success validate with invalid message_size_bytes")
	}

	network.FMessageSizeBytes = 8192
	if err := network.validate(); err == nil {
		t.Fatal("success validate with invalid fetch_timeout_ms")
	}

	network.FFetchTimeoutMS = 60_000
	if err := network.validate(); err == nil {
		t.Fatal("success validate with invalid queue_period_ms")
	}

	network.FQueuePeriodMS = 5_000
	if err := network.validate(); err != nil {
		t.Fatal(err)
	}

	network.FConnections = []string{"127.0.0.1:8080"}
	if err := network.validate(); err == nil {
		t.Fatal("success validate with invalid connections (1)")
	}

	network.FConnections = []string{"127.0.0.1"}
	if err := network.validate(); err == nil {
		t.Fatal("success validate with invalid connections (2)")
	}

	network.FConnections = []string{
		"http://127.0.0.1",
		"https://user:pasw@127.0.0.1",
	}
	if err := network.validate(); err != nil {
		t.Fatal(err)
	}

	if len(network.FConnections.GetByScheme("tcp")) != 0 {
		t.Fatal("len tcp connections != 0")
	}
	if len(network.FConnections.GetByScheme("http")) != 1 {
		t.Fatal("len http connections != 1")
	}
	if len(network.FConnections.GetByScheme("https")) != 1 {
		t.Fatal("len https connections != 1")
	}

	network, ok := gNetworks[CDefaultNetwork]
	if !ok {
		t.Fatal("not found network _test_network_")
	}

	if network.FMessageSizeBytes != 8192 {
		t.Fatal("network.FMessageSizeBytes != 8192")
	}

	networks := GetNetworks()
	newNetwork := networks[CDefaultNetwork]

	newNetworkKey := "new_network"
	neMessageSize := uint64(9_123)

	if _, ok := networks[newNetworkKey]; ok {
		t.Fatal("new network key already exist")
	}
	if newNetwork.FMessageSizeBytes == neMessageSize {
		t.Fatal("new set value already equal")
	}

	newNetwork.FMessageSizeBytes = neMessageSize
	networks[newNetworkKey] = newNetwork
	if err := SetNetworks(networks); err != nil {
		t.Fatal(err)
	}

	gotNetwork, ok := GetNetwork(newNetworkKey)
	if !ok {
		t.Fatal("new set network key not saved")
	}
	if gotNetwork.FMessageSizeBytes != neMessageSize {
		t.Fatal("new set value not saved")
	}

	if err := SetNetworks(map[string]SNetwork{}); err == nil {
		t.Fatal("success set networks without default")
	}
	if err := SetNetworks(map[string]SNetwork{CDefaultNetwork: SNetwork{}}); err == nil {
		t.Fatal("success set incorrect network")
	}
}
