package signer

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
)

const EmptyECDSAAddress = "0000000000000000000000000000000000000000"

// A secp256k1 api key. Txs are signed over the personal_sign digest of the 40-byte tx hash,
// keccak256("\x19Ethereum Signed Message:\n40" || txHash), as the circuit verifies them.
type ECDSAKeyManager struct {
	key *ecdsa.PrivateKey
}

var _ KeyManager = (*ECDSAKeyManager)(nil)

func NewECDSAKeyManager(privateKeyHex string) (*ECDSAKeyManager, error) {
	key, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid ecdsa private key: %w", err)
	}
	return &ECDSAKeyManager{key: key}, nil
}

// Derives the secp256k1 key from the same hex seed the Schnorr key manager uses (sha256 of the seed).
func NewECDSAKeyManagerFromSeed(seed string) (*ECDSAKeyManager, error) {
	seedBytes, err := hex.DecodeString(seed)
	if err != nil {
		return nil, fmt.Errorf("failed to decode seed hex string: %w", err)
	}
	if len(seedBytes) < 32 {
		return nil, fmt.Errorf("seed too short, should be at least 32 bytes")
	}
	digest := sha256.Sum256(append([]byte{3}, seedBytes...))
	key, err := crypto.ToECDSA(digest[:])
	if err != nil {
		return nil, fmt.Errorf("failed to derive ecdsa key from seed: %w", err)
	}
	return &ECDSAKeyManager{key: key}, nil
}

// The 32-byte digest signed for an L2 tx hash.
func ECDSASigningHash(txHash []byte) []byte {
	return accounts.TextHash(txHash)
}

// Returns the 65-byte `r || s || v` signature. Lighter recovers the public key from it and checks
// it against the registered address.
func (key *ECDSAKeyManager) Sign(hashedMessage []byte, _ hash.Hash) ([]byte, error) {
	sig, err := crypto.Sign(ECDSASigningHash(hashedMessage), key.key)
	if err != nil {
		return nil, fmt.Errorf("failed to sign with ecdsa key: %w", err)
	}
	return sig, nil
}

func (key *ECDSAKeyManager) KeyType() uint8 {
	return KeyTypeECDSA
}

// Domain separator of an ECDSA api key address, so it differs from the Ethereum address of the key.
const ECDSAAddressDomain = "LIGHTER_L2_ECDSA_V1"

// Address of an ECDSA api key: the last 20 bytes of keccak256(ECDSAAddressDomain || x || y).
func ECDSAAddress(pubKey *ecdsa.PublicKey) (address [ECDSAAddressLength]byte) {
	copy(address[:], crypto.Keccak256([]byte(ECDSAAddressDomain), crypto.FromECDSAPub(pubKey)[1:])[12:])
	return address
}

// Address of the public key, as stored in the api key. The public key itself is never sent.
func (key *ECDSAKeyManager) PubKeyBytes() (res []byte) {
	address := ECDSAAddress(&key.key.PublicKey)
	return address[:]
}

func (key *ECDSAKeyManager) PrvKeyBytes() []byte {
	return crypto.FromECDSA(key.key)
}
