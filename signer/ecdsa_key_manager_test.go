package signer

import (
	"encoding/hex"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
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

func TestECDSAKeccakKeyManagerSignsTheSigningHashAsIs(t *testing.T) {
	const privateKey = "0000000000000000000000000000000000000000000000000000000000000001"
	km, err := NewECDSAKeccakKeyManager(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	if km.KeyType() != KeyTypeECDSAKeccak {
		t.Fatalf("key type %d", km.KeyType())
	}
	pubKey := km.PubKeyBytes()

	signingHash := crypto.Keccak256([]byte("tx preimage"))
	sig, err := km.Sign(signingHash, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(sig) != ECDSASignatureLength || !crypto.VerifySignature(pubKey, signingHash, sig) {
		t.Fatal("the signature is not over the signing hash")
	}
	if crypto.VerifySignature(pubKey, ECDSASigningHash(signingHash), sig) {
		t.Fatal("the signing hash must not be wrapped with personal_sign")
	}

	// Only a 32-byte signing hash is signed: a 40-byte tx hash is not one.
	for _, length := range []int{0, 31, 33, 40} {
		if _, err = km.Sign(make([]byte, length), nil); err == nil {
			t.Fatalf("signed a %d-byte hash", length)
		}
	}

	// An ECDSA key signs the personal_sign digest of the tx hash.
	ecdsaKm, err := NewECDSAKeyManager(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	txHash := make([]byte, 40)
	sig, err = ecdsaKm.Sign(txHash, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !crypto.VerifySignature(pubKey, ECDSASigningHash(txHash), sig) {
		t.Fatal("the ecdsa signature is not over the personal_sign digest")
	}

	// Messages that are not txs are signed with personal_sign by both ECDSA key types.
	message := []byte("auth token")
	sig, err = km.SignMessage(message)
	if err != nil {
		t.Fatal(err)
	}
	if !crypto.VerifySignature(pubKey, ECDSASigningHash(message), sig) {
		t.Fatal("the message signature is not a personal_sign one")
	}
}
