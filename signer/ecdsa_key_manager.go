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

const EmptyECDSACompressedPubKey = "020000000000000000000000000000000000000000000000000000000000000000"

// A secp256k1 api key. A KeyTypeECDSA key signs txs over the personal_sign digest of the 40-byte
// Poseidon2 tx hash, keccak256("\x19Ethereum Signed Message:\n40" || txHash); a KeyTypeECDSAKeccak
// key signs the 32-byte Keccak tx hash itself. Both as the circuit verifies them.
type ECDSAKeyManager struct {
	key     *ecdsa.PrivateKey
	keyType uint8
}

var _ KeyManager = (*ECDSAKeyManager)(nil)

func NewECDSAKeyManager(privateKeyHex string) (*ECDSAKeyManager, error) {
	key, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid ecdsa private key: %w", err)
	}
	return &ECDSAKeyManager{key: key, keyType: KeyTypeECDSA}, nil
}

// The same secp256k1 key as an ECDSA-Keccak api key (KeyTypeECDSAKeccak): its txs are hashed with
// Keccak and the digest is signed directly.
func NewECDSAKeccakKeyManager(privateKeyHex string) (*ECDSAKeyManager, error) {
	key, err := NewECDSAKeyManager(privateKeyHex)
	if err != nil {
		return nil, err
	}
	key.keyType = KeyTypeECDSAKeccak
	return key, nil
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
	return &ECDSAKeyManager{key: key, keyType: KeyTypeECDSA}, nil
}

// The 32-byte digest a KeyTypeECDSA key signs for an L2 tx hash.
func ECDSASigningHash(txHash []byte) []byte {
	return accounts.TextHash(txHash)
}

// The 32-byte digest a KeyTypeECDSAKeccak key signs for an L2 tx hash: the Keccak tx hash itself.
// `txHash` is the digest, or the digest zero padded to the 40 bytes every tx hash is carried in.
func KeccakSigningHash(txHash []byte) ([]byte, error) {
	if len(txHash) < KeccakTxHashLength {
		return nil, fmt.Errorf("invalid keccak tx hash length %d", len(txHash))
	}
	for _, b := range txHash[KeccakTxHashLength:] {
		if b != 0 {
			return nil, fmt.Errorf("not a keccak tx hash: the padding is not zero")
		}
	}
	return txHash[:KeccakTxHashLength], nil
}

// Signs an L2 tx hash. Returns the 64-byte `r || s` signature (no recovery id).
func (key *ECDSAKeyManager) Sign(hashedMessage []byte, _ hash.Hash) ([]byte, error) {
	digest := ECDSASigningHash(hashedMessage)
	if key.keyType == KeyTypeECDSAKeccak {
		var err error
		if digest, err = KeccakSigningHash(hashedMessage); err != nil {
			return nil, err
		}
	}
	return key.signDigest(digest)
}

// Signs a message that is not a tx (an auth token) with personal_sign, whatever the key type.
func (key *ECDSAKeyManager) SignMessage(message []byte) ([]byte, error) {
	return key.signDigest(accounts.TextHash(message))
}

func (key *ECDSAKeyManager) signDigest(digest []byte) ([]byte, error) {
	sig, err := crypto.Sign(digest, key.key)
	if err != nil {
		return nil, fmt.Errorf("failed to sign with ecdsa key: %w", err)
	}
	// Trim 'v' from signature. We are not going to recover pk
	trimmed := make([]byte, ECDSASignatureLength)
	copy(trimmed, sig[:ECDSASignatureLength])
	return trimmed, nil
}

func (key *ECDSAKeyManager) KeyType() uint8 {
	return key.keyType
}

// Domain separator of an ECDSA api key address, so it differs from the Ethereum address of the key.
const ECDSAAddressDomain = "LIGHTER_L2_ECDSA_V1"

// The address Lighter returns for an ECDSA api key instead of its public key:
// the last 20 bytes of keccak256(ECDSAAddressDomain || x || y).
func (key *ECDSAKeyManager) Address() (address [20]byte) {
	copy(address[:], crypto.Keccak256([]byte(ECDSAAddressDomain), crypto.FromECDSAPub(&key.key.PublicKey)[1:])[12:])
	return address
}

// Compressed SEC1 encoding (02|03 || x), as registered in the api key.
func (key *ECDSAKeyManager) PubKeyBytes() (res []byte) {
	return crypto.CompressPubkey(&key.key.PublicKey)
}

func (key *ECDSAKeyManager) PrvKeyBytes() []byte {
	return crypto.FromECDSA(key.key)
}
