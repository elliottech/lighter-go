package txtypes

// Installs a secp256k1 ECDSA key into an api key slot (tx type 54). Same L1 wallet message as the
// Schnorr key change, with the 20-byte address of the key
// (zero padded to 66 hex characters) in place of the 40-byte Schnorr key.

import (
	"fmt"
	"strings"

	"github.com/elliottech/lighter-go/signer"
	g "github.com/elliottech/poseidon_crypto/field/goldilocks"
	p2 "github.com/elliottech/poseidon_crypto/hash/poseidon2_goldilocks_plonky2"
	"github.com/ethereum/go-ethereum/common"
)

var _ TxInfo = (*L2ChangeECDSAPubKeyTxInfo)(nil)

type L2ChangeECDSAPubKeyTxInfo struct {
	AccountIndex int64
	ApiKeyIndex  uint8

	// Address of the secp256k1 public key; the zero address revokes the slot
	PubKey [signer.ECDSAAddressLength]byte
	L1Sig  string

	ExpiredAt  int64
	Nonce      int64
	Sig        []byte
	SignedHash string `json:"-"`

	L2TxAttributes
}

func (txInfo *L2ChangeECDSAPubKeyTxInfo) GetTxType() uint8 {
	return TxTypeL2ChangeECDSAPubKey
}

func (txInfo *L2ChangeECDSAPubKeyTxInfo) GetTxInfo() (string, error) {
	return getTxInfo(txInfo)
}

func (txInfo *L2ChangeECDSAPubKeyTxInfo) GetTxHash() string {
	return txInfo.SignedHash
}

func (txInfo *L2ChangeECDSAPubKeyTxInfo) Validate() error {
	if err := txInfo.L2TxAttributes.Validate(); err != nil {
		return err
	}

	// AccountIndex
	if txInfo.AccountIndex < MinAccountIndex {
		return ErrFromAccountIndexTooLow
	}
	if txInfo.AccountIndex > MaxAccountIndex {
		return ErrFromAccountIndexTooHigh
	}

	// ApiKeyIndex
	if txInfo.ApiKeyIndex < MinApiKeyIndex {
		return ErrApiKeyIndexTooLow
	}

	if txInfo.ApiKeyIndex > MaxApiKeyIndex {
		return ErrApiKeyIndexTooHigh
	}

	if txInfo.Nonce < MinNonce {
		return ErrNonceTooLow
	}

	if txInfo.ExpiredAt < 0 || txInfo.ExpiredAt > MaxTimestamp {
		return ErrExpiredAtInvalid
	}

	return nil
}

func (txInfo *L2ChangeECDSAPubKeyTxInfo) GetL1SignatureBody(chainId uint32) string {
	signatureBody := fmt.Sprintf(
		TemplateChangeECDSAPubKey,
		strings.Repeat("0", 66-2*signer.ECDSAAddressLength)+common.Bytes2Hex(txInfo.PubKey[:]),
		getHex10FromUint64(uint64(txInfo.Nonce)),
		getHex10FromUint64(uint64(txInfo.AccountIndex)),
		getHex10FromUint64(uint64(txInfo.ApiKeyIndex)),
		getHex10FromUint64(uint64(txInfo.ExpiredAt)),
		getHex10FromUint64(uint64(chainId)),
	)
	return signatureBody
}

func (txInfo *L2ChangeECDSAPubKeyTxInfo) GetL1AddressBySignature(chainId uint32) common.Address {
	return calculateL1AddressBySignature(txInfo.GetL1SignatureBody(chainId), txInfo.L1Sig)
}

func (txInfo *L2ChangeECDSAPubKeyTxInfo) Hash(lighterChainId uint32) (msgHash []byte, err error) {
	elems := make([]g.GoldilocksField, 0, 15)

	elems = append(elems, g.GoldilocksField(lighterChainId))
	elems = append(elems, g.GoldilocksField(TxTypeL2ChangeECDSAPubKey))
	elems = append(elems, g.GoldilocksField(txInfo.Nonce))
	elems = append(elems, g.GoldilocksField(txInfo.ExpiredAt))

	elems = append(elems, g.GoldilocksField(txInfo.AccountIndex))
	elems = append(elems, g.GoldilocksField(txInfo.ApiKeyIndex))

	elems = append(elems, ECDSAPubKeyFieldElements(txInfo.PubKey)...)

	txHash := p2.HashToQuinticExtension(elems)
	return txInfo.L2TxAttributes.AggregateTxHash(txHash)
}
