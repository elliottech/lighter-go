package signer

import (
	"encoding/hex"
	"testing"
)

func TestECDSAKeyManagerAddress(t *testing.T) {
	// The secp256k1 generator point, private key 1.
	key, err := NewECDSAKeyManager("0000000000000000000000000000000000000000000000000000000000000001")
	if err != nil {
		t.Fatal(err)
	}
	address := key.Address()
	if got := hex.EncodeToString(address[:]); got != "c7cddbf948d1f78144306ac73f197482fe035c2a" {
		t.Fatalf("unexpected address %s", got)
	}
}
