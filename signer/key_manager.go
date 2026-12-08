package signer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"math/big"

	curve "github.com/elliottech/poseidon_crypto/curve/ecgfp5"
	gFp5 "github.com/elliottech/poseidon_crypto/field/goldilocks_quintic_extension"
	schnorr "github.com/elliottech/poseidon_crypto/signature/schnorr"
)

type Signer interface {
	Sign(message []byte, hFunc hash.Hash) ([]byte, error)
}

type KeyManager interface {
	Signer
	KeyType() uint8 // KeyTypeSchnorr (0) or KeyTypeECDSA (1)
	PubKeyBytes() []byte
	PrvKeyBytes() []byte
}

const (
	KeyTypeSchnorr uint8 = 0
	KeyTypeECDSA   uint8 = 1

	// r || s || v, v being the recovery id (0 or 1)
	ECDSASignatureLength   = 65
	SchnorrSignatureLength = 80

	// An ECDSA api key is registered as the address of its secp256k1 public key: the last 20 bytes
	// of keccak256("LIGHTER_L2_ECDSA_V1" || x || y).
	// The public key itself is only revealed to Lighter by its signatures.
	ECDSAAddressLength  = 20
	SchnorrPubKeyLength = 40
)

const EmptySchnorrPubKey = "00000000000000000000000000000000000000000000000000000000000000000000000000000000"

type keyManager struct {
	key curve.ECgFp5Scalar
}

// hex string seed should be at least 32 bytes when decoded
func NewSeedKeyManager(seed string) (KeyManager, error) {
	return &keyManager{key: GetScalarFromSeed(seed)}, nil
}

func NewKeyManager(b []byte) (KeyManager, error) {
	if len(b) != 40 {
		return nil, fmt.Errorf("invalid private key length. expected: 40 got: %v", len(b))
	}
	return &keyManager{key: curve.ScalarElementFromLittleEndianBytes(b)}, nil
}

func (key *keyManager) Sign(hashedMessage []byte, hFunc hash.Hash) ([]byte, error) {
	hashedMessageAsQuinticExtension, err := gFp5.FromCanonicalLittleEndianBytes(hashedMessage)
	if err != nil {
		return nil, fmt.Errorf("failed to parse message while signing. message: %v err: %w", hashedMessage, err)
	}
	return schnorr.SchnorrSignHashedMessage(hashedMessageAsQuinticExtension, key.key).ToBytes(), nil
}

func (key *keyManager) KeyType() uint8 {
	return KeyTypeSchnorr
}

func (key *keyManager) PubKeyBytes() (res []byte) {
	return schnorr.SchnorrPkFromSk(key.key).ToLittleEndianBytes()
}

func (key *keyManager) PrvKeyBytes() []byte {
	return key.key.ToLittleEndianBytes()
}

func GetScalarFromSeed(seed string) curve.ECgFp5Scalar {
	seedBytes, err := hex.DecodeString(seed)
	if err != nil {
		panic(fmt.Sprintf("failed to decode seed hex string: %v", err))
	}

	if len(seedBytes) < 32 {
		panic("seed too short, should be at least 32 bytes")
	}

	hasher := sha256.New()
	hasher.Write([]byte{1})
	hasher.Write(seedBytes)

	part1 := hasher.Sum(nil)

	hasher.Reset()
	hasher.Write([]byte{2})
	hasher.Write(seedBytes)
	part2 := hasher.Sum(nil)

	combined := make([]byte, 40)
	copy(combined[0:32], part1)
	copy(combined[32:40], part2)

	return curve.FromNonCanonicalBigInt(new(big.Int).SetBytes(combined))
}
