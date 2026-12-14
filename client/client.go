package client

import (
	"encoding/hex"
	"fmt"
	"strings"
	"sync"

	"github.com/elliottech/lighter-go/signer"
	curve "github.com/elliottech/poseidon_crypto/curve/ecgfp5"
	schnorr "github.com/elliottech/poseidon_crypto/signature/schnorr"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

// SharedClientManager holds the global txClient and backupTxClients
// This will be managed by both sharedlib and wasm builds
// Supports multiple accounts and API keys with thread safety
var (
	txClientMu              sync.Mutex
	defaultTxClient         *TxClient
	defaultClientPerAccount = make(map[int64]*TxClient)
	allTxClients            map[int64]map[uint8]*TxClient // accountIndex -> apiKeyIndex -> client
)

// GenerateAPIKey generates a new secp256k1 ECDSA API key pair (32-byte private key, 33-byte compressed public key).
// Register it with SignChangeECDSAPubKey. Use GenerateSchnorrAPIKey for the legacy 40-byte Schnorr keys.
func GenerateAPIKey() (string, string, error) {
	key, err := crypto.GenerateKey()
	if err != nil {
		return "", "", err
	}
	publicKeyStr := hexutil.Encode(crypto.CompressPubkey(&key.PublicKey))
	privateKeyStr := hexutil.Encode(crypto.FromECDSA(key))

	return privateKeyStr, publicKeyStr, nil
}

// GenerateSchnorrAPIKey generates a new Schnorr API key pair (40-byte private and public keys). Register it with SignChangePubKey.
func GenerateSchnorrAPIKey() (string, string, error) {
	key := curve.SampleScalar()
	publicKeyStr := hexutil.Encode(schnorr.SchnorrPkFromSk(key).ToLittleEndianBytes())
	privateKeyStr := hexutil.Encode(key.ToLittleEndianBytes())

	return privateKeyStr, publicKeyStr, nil
}

// GetClient retrieves a client for specific account and API key
// If apiKeyIndex==255 && accountIndex==-1, returns default client
func GetClient(apiKeyIndex uint8, accountIndex int64) (*TxClient, error) {
	txClientMu.Lock()
	defer txClientMu.Unlock()

	if apiKeyIndex == 255 && accountIndex != -1 {
		client := defaultClientPerAccount[accountIndex]
		if client != nil {
			return client, nil
		}
	}

	// Special case: return default client
	if apiKeyIndex == 255 && accountIndex == -1 {
		if defaultTxClient == nil {
			return nil, fmt.Errorf("client is not created, call CreateClient() first")
		}
		return defaultTxClient, nil
	}

	// Look up client in double map
	var c *TxClient
	if allTxClients[accountIndex] != nil {
		c = allTxClients[accountIndex][apiKeyIndex]
	}

	if c == nil {
		return nil, fmt.Errorf("client is not created for apiKeyIndex: %v accountIndex: %v", apiKeyIndex, accountIndex)
	}
	return c, nil
}

// CreateClient creates a new TxClient and stores it
// httpClientFactory is a function that creates an HTTP client from a URL string
func CreateClient(httpClient MinimalHTTPClient, privateKey string, chainId uint32, apiKeyIndex uint8, accountIndex int64) (*TxClient, error) {
	if accountIndex <= 0 {
		return nil, fmt.Errorf("invalid account index")
	}

	return createClient(httpClient, privateKey, chainId, apiKeyIndex, accountIndex, false)
}

// CreateECDSAKeccakClient is CreateClient for an ECDSA-Keccak api key, which signs the Keccak signing hash of a tx; the tx hash stays the Poseidon2 one.
func CreateECDSAKeccakClient(httpClient MinimalHTTPClient, privateKey string, chainId uint32, apiKeyIndex uint8, accountIndex int64) (*TxClient, error) {
	if accountIndex <= 0 {
		return nil, fmt.Errorf("invalid account index")
	}

	return createClient(httpClient, privateKey, chainId, apiKeyIndex, accountIndex, true)
}

func createClient(httpClient MinimalHTTPClient, privateKey string, chainId uint32, apiKeyIndex uint8, accountIndex int64, keccak bool) (*TxClient, error) {
	txClientInstance, err := newTxClient(httpClient, privateKey, accountIndex, apiKeyIndex, chainId, keccak)
	if err != nil {
		return nil, fmt.Errorf("error occurred when creating TxClient. err: %v", err)
	}

	txClientMu.Lock()
	if allTxClients == nil {
		allTxClients = make(map[int64]map[uint8]*TxClient)
	}
	if allTxClients[accountIndex] == nil {
		allTxClients[accountIndex] = make(map[uint8]*TxClient)
	}
	allTxClients[accountIndex][apiKeyIndex] = txClientInstance

	// Update default client (most recently created becomes default)
	defaultTxClient = txClientInstance
	defaultClientPerAccount[accountIndex] = txClientInstance
	txClientMu.Unlock()

	return txClientInstance, nil
}

// Check validates that the client exists and the API key matches the one on the server
func (c *TxClient) Check() error {
	if c.HTTP() == nil {
		return fmt.Errorf("apiClient should not be nil")
	}
	// check that the API key registered on Lighter matches this one
	publicKey, keyType, err := c.HTTP().GetApiKey(c.accountIndex, c.apiKeyIndex)
	if err != nil {
		return fmt.Errorf("failed to get Api Keys. err: %v", err)
	}

	pubKeyStr := hex.EncodeToString(c.GetKeyManager().PubKeyBytes())
	// Lighter returns an ECDSA api key as the checksummed 0x address of its public key, and a Schnorr key as plain hex.
	if ecdsaKey, ok := c.GetKeyManager().(*signer.ECDSAKeyManager); ok {
		address := ecdsaKey.Address()
		pubKeyStr = hex.EncodeToString(address[:])
	}
	// Both ECDSA key types of one secp256k1 key have the same address, so the key type is compared too.
	ownKeyType := c.GetKeyManager().KeyType()
	matches := func(publicKey string, keyType uint8) bool {
		return keyType == ownKeyType && strings.EqualFold(strings.TrimPrefix(publicKey, "0x"), pubKeyStr)
	}

	if matches(publicKey, keyType) {
		return nil
	}

	// Cached value may be stale (e.g. api keys were rotated server-side).
	// Bust the cache and let GetApiKey refetch.
	c.HTTP().InvalidateApiKeys(c.accountIndex)
	publicKey, keyType, err = c.HTTP().GetApiKey(c.accountIndex, c.apiKeyIndex)
	if err != nil {
		return fmt.Errorf("failed to get Api Keys. err: %v", err)
	}
	if !matches(publicKey, keyType) {
		return fmt.Errorf("private key does not match the one on Lighter. ownPubKey: %s ownKeyType: %d response: %+v keyType: %d", pubKeyStr, ownKeyType, publicKey, keyType)
	}
	return nil
}
