package txtypes

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestL2SetRFQ_DirectedL1Sig(t *testing.T) {
	tx := &L2SetRFQTxInfo{
		AccountIndex:          19,
		ApiKeyIndex:           3,
		SystemAssetIndex:      2,
		PerpsLegMarketIndex:   NilMarketIndex,
		SpotLegMarketIndex:    NilMarketIndex,
		RecipientAccountIndex: 20,
		RFQExpiredAt:          1700000060000,
		ExpiredAt:             1700000600000,
		Nonce:                 7,
	}
	for i := range tx.OptionsLegMarketIndexes {
		tx.OptionsLegMarketIndexes[i] = NilMarketIndex
	}
	tx.OptionsLegMarketIndexes[0] = 100
	tx.OptionsLegSizes[0] = 1000
	tx.OptionsLegIsAsks[0] = 0

	const chainId uint32 = 300
	hashBefore, err := tx.Hash(chainId)
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}

	body, err := tx.GetL1SignatureBody(chainId)
	if err != nil {
		t.Fatalf("GetL1SignatureBody failed: %v", err)
	}
	wantBody := "Set Directed RFQ\n\ntx hash: 0x" + hex.EncodeToString(hashBefore) + "\nOnly sign this message for a trusted client!"
	if body != wantBody {
		t.Fatalf("unexpected L1 signature body:\ngot:  %q\nwant: %q", body, wantBody)
	}

	privKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey failed: %v", err)
	}
	wantAddr := crypto.PubkeyToAddress(privKey.PublicKey)

	sig, err := crypto.Sign(accounts.TextHash([]byte(body)), privKey)
	if err != nil {
		t.Fatalf("crypto.Sign failed: %v", err)
	}
	sig[64] += 27
	tx.L1Sig = hexutil.Encode(sig)

	if err := tx.Validate(); err != nil {
		t.Fatalf("Validate failed with valid L1Sig: %v", err)
	}

	gotAddr, err := tx.GetL1AddressBySignature(chainId)
	if err != nil {
		t.Fatalf("GetL1AddressBySignature failed: %v", err)
	}
	if gotAddr != wantAddr {
		t.Fatalf("recovered address mismatch: got %s want %s", gotAddr.Hex(), wantAddr.Hex())
	}

	hashAfter, err := tx.Hash(chainId)
	if err != nil {
		t.Fatalf("Hash after L1Sig failed: %v", err)
	}
	if hex.EncodeToString(hashAfter) != hex.EncodeToString(hashBefore) {
		t.Fatalf("L1Sig must not change L2 tx hash")
	}

	// Malformed L1Sig fails validation.
	tx.L1Sig = "0x" + strings.Repeat("aa", 64)
	if err := tx.Validate(); err != ErrInvalidL1Signature {
		t.Fatalf("expected ErrInvalidL1Signature, got %v", err)
	}
}
