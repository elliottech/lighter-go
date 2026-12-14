package client

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/elliottech/lighter-go/signer"
	"github.com/elliottech/lighter-go/types"
	"github.com/elliottech/lighter-go/types/txtypes"
	"github.com/ethereum/go-ethereum/crypto"
)

// The secp256k1 generator point, private key 1.
const testECDSAKey = "0000000000000000000000000000000000000000000000000000000000000001"

func testOps() *types.TransactOpts {
	account, apiKey, nonce := int64(7), uint8(3), int64(11)
	return &types.TransactOpts{FromAccountIndex: &account, ApiKeyIndex: &apiKey, Nonce: &nonce, ExpiredAt: 1_900_000_000_000}
}

// An ECDSA-Keccak key signs the Keccak signing hash itself; an ECDSA key keeps signing the
// personal_sign digest of the Poseidon2 tx hash. The tx hash is the Poseidon2 one for both.
func TestECDSAKeccakClientSignsRawKeccakHash(t *testing.T) {
	req := &types.CreateOrderTxReq{MarketIndex: 1, ClientOrderIndex: 5, BaseAmount: 100, Price: 2000, IsAsk: 1, TimeInForce: 1, OrderExpiry: 1_800_000_000_000}

	keccakClient, err := NewECDSAKeccakTxClient(nil, testECDSAKey, 7, 3, 304)
	if err != nil {
		t.Fatal(err)
	}
	if keccakClient.GetKeyManager().KeyType() != signer.KeyTypeECDSAKeccak {
		t.Fatal("not an ecdsa keccak key")
	}
	tx, err := keccakClient.GetCreateOrderTransaction(req, testOps())
	if err != nil {
		t.Fatal(err)
	}
	keccakHash, err := txtypes.KeccakSigningHash(tx, 304)
	if err != nil {
		t.Fatal(err)
	}
	pubKey := keccakClient.GetKeyManager().PubKeyBytes()
	if len(tx.Sig) != signer.ECDSASignatureLength || !crypto.VerifySignature(pubKey, keccakHash, tx.Sig) {
		t.Fatal("the signature is not over the raw keccak signing hash")
	}
	txHash, err := tx.Hash(304)
	if err != nil {
		t.Fatal(err)
	}
	if tx.SignedHash != hex.EncodeToString(txHash) {
		t.Fatal("the tx hash of an ecdsa keccak tx must stay the poseidon2 one")
	}
	if crypto.VerifySignature(pubKey, signer.ECDSASigningHash(txHash), tx.Sig) {
		t.Fatal("an ecdsa keccak key must not sign the tx hash")
	}
	tampered := *tx
	tampered.Price++
	tamperedHash, err := txtypes.KeccakSigningHash(&tampered, 304)
	if err != nil {
		t.Fatal(err)
	}
	if crypto.VerifySignature(pubKey, tamperedHash, tx.Sig) {
		t.Fatal("the signature must not verify for another tx")
	}

	ecdsaClient, err := NewTxClient(nil, testECDSAKey, 7, 3, 304)
	if err != nil {
		t.Fatal(err)
	}
	if ecdsaClient.GetKeyManager().KeyType() != signer.KeyTypeECDSA {
		t.Fatal("not an ecdsa key")
	}
	legacyTx, err := ecdsaClient.GetCreateOrderTransaction(req, testOps())
	if err != nil {
		t.Fatal(err)
	}
	poseidonHash, err := legacyTx.Hash(304)
	if err != nil {
		t.Fatal(err)
	}
	if legacyTx.SignedHash != tx.SignedHash {
		t.Fatal("the tx hash must not depend on the key type")
	}
	if !crypto.VerifySignature(pubKey, signer.ECDSASigningHash(poseidonHash), legacyTx.Sig) {
		t.Fatal("the ecdsa signature is not over the personal_sign digest of the poseidon2 tx hash")
	}
	if bytes.Equal(legacyTx.Sig, tx.Sig) || crypto.VerifySignature(pubKey, keccakHash, legacyTx.Sig) {
		t.Fatal("the two key types must sign different digests")
	}
}

// A change_ecdsa_pub_key tx signed by an ECDSA-Keccak key installs key type 2 and is signed over
// the Keccak signing hash, which commits to the key type.
func TestECDSAKeccakClientChangeECDSAPubKey(t *testing.T) {
	keccakClient, err := NewECDSAKeccakTxClient(nil, testECDSAKey, 7, 3, 304)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := keccakClient.GetChangeECDSAPubKeyTransaction(&types.ChangeECDSAPubKeyReq{}, testOps())
	if err != nil {
		t.Fatal(err)
	}
	if tx.KeyType != signer.KeyTypeECDSAKeccak {
		t.Fatalf("installed key type %d", tx.KeyType)
	}
	keccakHash, err := txtypes.KeccakSigningHash(tx, 304)
	if err != nil {
		t.Fatal(err)
	}
	if !crypto.VerifySignature(tx.PubKey[:], keccakHash, tx.Sig) {
		t.Fatal("the signature is not over the raw keccak signing hash")
	}

	ecdsaClient, err := NewTxClient(nil, testECDSAKey, 7, 3, 304)
	if err != nil {
		t.Fatal(err)
	}
	legacyTx, err := ecdsaClient.GetChangeECDSAPubKeyTransaction(&types.ChangeECDSAPubKeyReq{}, testOps())
	if err != nil {
		t.Fatal(err)
	}
	if legacyTx.KeyType != 0 {
		t.Fatalf("an ecdsa key must not set the key type, got %d", legacyTx.KeyType)
	}
}
