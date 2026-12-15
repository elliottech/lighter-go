package signer

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"strings"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
)

const EmptyECDSACompressedPubKey = "020000000000000000000000000000000000000000000000000000000000000000"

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

// Returns the 64-byte `r || s` signature (no recovery id).
func (key *ECDSAKeyManager) Sign(hashedMessage []byte, _ hash.Hash) ([]byte, error) {
	sig, err := crypto.Sign(ECDSASigningHash(hashedMessage), key.key)
	if err != nil {
		return nil, fmt.Errorf("failed to sign with ecdsa key: %w", err)
	}
	// Trim 'v' from signature. We are not going to recover pk
	trimmed := make([]byte, ECDSASignatureLength)
	copy(trimmed, sig[:ECDSASignatureLength])
	return trimmed, nil
}

func (key *ECDSAKeyManager) KeyType() uint8 {
	return KeyTypeECDSA
}

// Domain separators of an ECDSA api key address, so it differs from the Ethereum address of the key.
const (
	ECDSAAddressDomain   = "LIGHTER_L2_ECDSA_V1"
	RHECDSAAddressDomain = "LIGHTER_RH_ECDSA_V1"
)

// ECDSAAddressDomainForURL is the domain of the Lighter API at url: RHECDSAAddressDomain on Robinhood Chain.
func ECDSAAddressDomainForURL(url string) string {
	if strings.Contains(url, "api.rh.") || strings.Contains(url, "api.rh-") {
		return RHECDSAAddressDomain
	}
	return ECDSAAddressDomain
}

func (key *ECDSAKeyManager) Address() [20]byte {
	return key.AddressWithDomain(ECDSAAddressDomain)
}

// The address Lighter returns for an ECDSA api key instead of its public key:
// the last 20 bytes of keccak256(domain || x || y).
func (key *ECDSAKeyManager) AddressWithDomain(domain string) (address [20]byte) {
	copy(address[:], crypto.Keccak256([]byte(domain), crypto.FromECDSAPub(&key.key.PublicKey)[1:])[12:])
	return address
}

// Compressed SEC1 encoding (02|03 || x), as registered in the api key.
func (key *ECDSAKeyManager) PubKeyBytes() (res []byte) {
	return crypto.CompressPubkey(&key.key.PublicKey)
}

func (key *ECDSAKeyManager) PrvKeyBytes() []byte {
	return crypto.FromECDSA(key.key)
}
