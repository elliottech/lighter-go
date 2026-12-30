//go:build js && wasm

package main

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/elliottech/lighter-go/signer"
	"github.com/elliottech/lighter-go/types/txtypes"
	curve "github.com/elliottech/poseidon_crypto/curve/ecgfp5"
	g "github.com/elliottech/poseidon_crypto/field/goldilocks"
	p2 "github.com/elliottech/poseidon_crypto/hash/poseidon2_goldilocks"
	schnorr "github.com/elliottech/poseidon_crypto/signature/schnorr"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

const (
	defaultExpireTime = time.Minute*10 - time.Second
)

var errExpiredAtRequired = errors.New("expired at is required for an ecdsa change pubkey")

type LightClient struct {
	chainId      uint32
	accountIndex *int64
	apiKeyIndex  uint8
	keyManager   signer.KeyManager
	skipNonce    bool
}

func NewLightClient(seed string, chainId uint32) (*LightClient, error) {
	// Keep input policy in the WASM adapter; the shared signer retains its
	// existing panic/error contracts for other Go callers.
	decoded, err := hex.DecodeString(seed)
	if err != nil {
		return nil, fmt.Errorf("seed must be hexadecimal")
	}
	if len(decoded) < 32 {
		return nil, fmt.Errorf("seed too short, should be at least 32 bytes")
	}
	keyManager, err := signer.NewSeedKeyManager(seed)
	if err != nil {
		return nil, err
	}

	return &LightClient{
		chainId:    chainId,
		keyManager: keyManager,
	}, nil
}

func NewLightClientByPrv(prv string, chainId uint32) (*LightClient, error) {
	prv = strings.TrimPrefix(prv, "0x")
	prvBytes, err := hex.DecodeString(prv)
	if err != nil {
		return nil, fmt.Errorf("failed to decode private key hex string: %w", err)
	}

	// Enforce the browser signer policy here, without narrowing the shared
	// signer package's historical 40-byte import contract.
	if len(prvBytes) != 40 {
		return nil, fmt.Errorf("private key length is not 40 bytes, length: %d", len(prvBytes))
	}
	reversed := make([]byte, len(prvBytes))
	for i := range prvBytes {
		reversed[len(prvBytes)-1-i] = prvBytes[i]
	}
	scalar := new(big.Int).SetBytes(reversed)
	if scalar.Sign() == 0 || scalar.Cmp(curve.ORDER) >= 0 {
		return nil, fmt.Errorf("private key must be a nonzero canonical scalar")
	}

	keyManager, err := signer.NewKeyManager(prvBytes)
	if err != nil {
		return nil, err
	}

	return &LightClient{
		chainId:    chainId,
		keyManager: keyManager,
	}, nil
}

func NewECDSALightClient(seed string, chainId uint32) (*LightClient, error) {
	key, err := signer.NewECDSAKeyManagerFromSeed(strings.TrimPrefix(seed, "0x"))
	if err != nil {
		return nil, err
	}
	return &LightClient{chainId: chainId, keyManager: key}, nil
}

func NewECDSALightClientByPrv(prv string, chainId uint32) (*LightClient, error) {
	key, err := signer.NewECDSAKeyManager(strings.TrimPrefix(prv, "0x"))
	if err != nil {
		return nil, err
	}
	return &LightClient{chainId: chainId, keyManager: key}, nil
}

func (c *LightClient) SetAccountIndex(accountIndex int64) {
	c.accountIndex = &accountIndex
}

func (c *LightClient) SetApiKeyIndex(apiKeyIndex uint8) {
	c.apiKeyIndex = apiKeyIndex
}

func (c *LightClient) SetSkipNonce(skipNonce bool) {
	c.skipNonce = skipNonce
}

func (c *LightClient) KeyManager() signer.KeyManager {
	return c.keyManager
}

func (c *LightClient) ChainId() uint32 {
	return c.chainId
}

func (c *LightClient) FullFillDefaultOps(ops *TransactOpts) (*TransactOpts, error) {
	if ops == nil {
		ops = new(TransactOpts)
	}
	if ops.ExpiredAt == 0 {
		ops.ExpiredAt = time.Now().Add(defaultExpireTime).UnixMilli()
	}
	if ops.FromAccountIndex == nil {
		if c.accountIndex != nil {
			accountIndex := *c.accountIndex
			ops.FromAccountIndex = &accountIndex
		}
	}
	if ops.ApiKeyIndex == nil {
		ops.ApiKeyIndex = &c.apiKeyIndex
	}
	if c.skipNonce {
		ops.SkipNonce = true
	}

	return ops, nil
}

func (c *LightClient) GenerateChangePubKeySignBody(txData *ChangePubKeyReq, ops *TransactOpts) (string, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return "", err
	}

	txInfo, err := ConstructChangePubKeyTx(c.keyManager, c.chainId, txData, ops)
	if err != nil {
		return "", err
	}
	return txInfo.GetL1SignatureBody(), nil
}

// The wallet signs the expiry, so the caller picks it and passes the same value when building the tx.
func (c *LightClient) GenerateChangeECDSAPubKeySignBody(txData *ChangeECDSAPubKeyReq, ops *TransactOpts) (string, error) {
	if ops == nil || ops.ExpiredAt <= 0 {
		return "", errExpiredAtRequired
	}
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return "", err
	}

	txInfo, err := ConstructChangeECDSAPubKeyTx(c.keyManager, c.chainId, txData, ops)
	if err != nil {
		return "", err
	}
	return txInfo.GetL1SignatureBody(c.chainId), nil
}

func (c *LightClient) GenerateTransferSignBody(txData *TransferTxReq, ops *TransactOpts) (string, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return "", err
	}

	txInfo, err := ConstructTransferTx(c.keyManager, c.chainId, txData, ops)
	if err != nil {
		return "", err
	}
	return txInfo.GetL1SignatureBody(c.chainId), nil
}

func (c *LightClient) GenerateApproveIntegratorSignBody(txData *ApproveIntegratorTxReq, ops *TransactOpts) (string, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return "", err
	}

	txInfo, err := ConstructApproveIntegratorTx(c.keyManager, c.chainId, txData, ops)
	if err != nil {
		return "", err
	}
	return txInfo.GetL1SignatureBody(c.chainId), nil
}

func (c *LightClient) GetApproveIntegratorTransaction(tx *ApproveIntegratorTxReq, ops *TransactOpts, signatureList ...string) (*txtypes.L2ApproveIntegratorTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}

	txInfo, err := ConstructApproveIntegratorTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}

	signature := ""
	if len(signatureList) == 0 {
		return nil, errors.New("signature is expected to be passed")
	} else if len(signatureList) == 1 {
		signature = signatureList[0]
	} else {
		return nil, errors.New("multiple signatures provided")
	}

	if signature != "" && signature != "0x" {
		txInfo.L1Sig = signature
	}

	if err := txInfo.Validate(); err != nil {
		return nil, err
	}

	return txInfo, nil
}

func (c *LightClient) GetChangePubKeyTransaction(tx *ChangePubKeyReq, ops *TransactOpts, signatureList ...string) (*txtypes.L2ChangePubKeyTxInfo, error) {
	if c.keyManager == nil {
		return nil, fmt.Errorf("key manager is nil")
	}

	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}

	txInfo, err := ConstructChangePubKeyTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}

	signature := ""
	if len(signatureList) == 0 {
		return nil, errors.New("signature is expected to be passed")
	} else if len(signatureList) == 1 {
		signature = signatureList[0]
	} else {
		return nil, errors.New("multiple signatures provided")
	}

	txInfo.L1Sig = signature
	if err := txInfo.Validate(); err != nil {
		return nil, err
	}

	return txInfo, nil
}

func (c *LightClient) GetChangeECDSAPubKeyTransaction(tx *ChangeECDSAPubKeyReq, ops *TransactOpts, signatureList ...string) (*txtypes.L2ChangeECDSAPubKeyTxInfo, error) {
	if c.keyManager == nil {
		return nil, fmt.Errorf("key manager is nil")
	}

	if ops == nil || ops.ExpiredAt <= 0 {
		return nil, errExpiredAtRequired
	}
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}

	txInfo, err := ConstructChangeECDSAPubKeyTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}

	signature := ""
	if len(signatureList) == 0 {
		return nil, errors.New("signature is expected to be passed")
	} else if len(signatureList) == 1 {
		signature = signatureList[0]
	} else {
		return nil, errors.New("multiple signatures provided")
	}

	txInfo.L1Sig = signature
	return txInfo, nil
}

func (c *LightClient) GetCreateSubAccountTransaction(ops *TransactOpts) (*txtypes.L2CreateSubAccountTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructCreateSubAccountTx(c.keyManager, c.chainId, ops)
}

func (c *LightClient) GetCreatePublicPoolTransaction(tx *CreatePublicPoolTxReq, ops *TransactOpts) (*txtypes.L2CreatePublicPoolTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructCreatePublicPoolTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetUpdatePublicPoolTransaction(tx *UpdatePublicPoolTxReq, ops *TransactOpts) (*txtypes.L2UpdatePublicPoolTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructUpdatePublicPoolTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetCreateOrderTransaction(tx *CreateOrderTxReq, ops *TransactOpts) (*txtypes.L2CreateOrderTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructCreateOrderTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetCancelOrderTransaction(tx *CancelOrderTxReq, ops *TransactOpts) (*txtypes.L2CancelOrderTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructL2CancelOrderTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetWithdrawTransaction(tx *WithdrawTxReq, ops *TransactOpts) (*txtypes.L2WithdrawTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructWithdrawTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetCancelAllOrdersTransaction(tx *CancelAllOrdersTxReq, ops *TransactOpts) (*txtypes.L2CancelAllOrdersTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructL2CancelAllOrdersTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetModifyOrderTransaction(tx *ModifyOrderTxReq, ops *TransactOpts) (*txtypes.L2ModifyOrderTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructL2ModifyOrderTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetTransferTransaction(tx *TransferTxReq, ops *TransactOpts, signatureList ...string) (*txtypes.L2TransferTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}

	txInfo, err := ConstructTransferTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}

	signature := ""
	if len(signatureList) == 0 {
		return nil, errors.New("signature is expected to be passed")
	} else if len(signatureList) == 1 {
		signature = signatureList[0]
	} else {
		return nil, errors.New("multiple signatures provided")
	}

	if signature != "" && signature != "0x" {
		txInfo.L1Sig = signature
	}

	if err := txInfo.Validate(); err != nil {
		return nil, err
	}

	return txInfo, nil
}

func (c *LightClient) GetMintSharesTransaction(tx *MintSharesTxReq, ops *TransactOpts) (*txtypes.L2MintSharesTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructMintSharesTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetBurnSharesTransaction(tx *BurnSharesTxReq, ops *TransactOpts) (*txtypes.L2BurnSharesTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructBurnSharesTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetStakeAssetsTransaction(tx *StakeAssetsTxReq, ops *TransactOpts) (*txtypes.L2StakeAssetsTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructStakeAssetsTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetUnstakeAssetsTransaction(tx *UnstakeAssetsTxReq, ops *TransactOpts) (*txtypes.L2UnstakeAssetsTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructUnstakeAssetsTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetUpdateLeverageTransaction(tx *UpdateLeverageTxReq, ops *TransactOpts) (*txtypes.L2UpdateLeverageTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructUpdateLeverageTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetUpdateAccountConfigTransaction(tx *UpdateAccountConfigTxReq, ops *TransactOpts) (*txtypes.L2UpdateAccountConfigTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructUpdateAccountConfigTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetUpdateAccountAssetConfigTransaction(tx *UpdateAccountAssetConfigTxReq, ops *TransactOpts) (*txtypes.L2UpdateAccountAssetConfigTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructUpdateAccountAssetConfigTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetUpdateMarginTransaction(tx *UpdateMarginTxReq, ops *TransactOpts) (*txtypes.L2UpdateMarginTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructUpdateMarginTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetCreateGroupedOrdersTransaction(tx *CreateGroupedOrdersTxReq, ops *TransactOpts) (*txtypes.L2CreateGroupedOrdersTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructL2CreateGroupedOrdersTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetBinaryOptionsOperatorCreateMarketTransaction(tx *BinaryOptionsOperatorCreateMarketTxReq, ops *TransactOpts) (*txtypes.BinaryOptionsOperatorCreateMarketTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructBinaryOptionsOperatorCreateMarketTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetBinaryOptionsOperatorUpdateMarketTransaction(tx *BinaryOptionsOperatorUpdateMarketTxReq, ops *TransactOpts) (*txtypes.BinaryOptionsOperatorUpdateMarketTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructBinaryOptionsOperatorUpdateMarketTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetBinaryOptionsOperatorSettleMarketTransaction(tx *BinaryOptionsOperatorSettleMarketTxReq, ops *TransactOpts) (*txtypes.BinaryOptionsOperatorSettleMarketTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructBinaryOptionsOperatorSettleMarketTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetSetMMPTransaction(tx *SetMMPTxReq, ops *TransactOpts) (*txtypes.L2SetMMPTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructSetMMPTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) GetResetMMPTransaction(tx *ResetMMPTxReq, ops *TransactOpts) (*txtypes.L2ResetMMPTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	return ConstructResetMMPTx(c.keyManager, c.chainId, tx, ops)
}

func (c *LightClient) SignMessage(message string) (string, error) {
	switch keyType := c.keyManager.KeyType(); keyType {
	case signer.KeyTypeSchnorr:
		return c.signMessageSchnorr(message)
	case signer.KeyTypeECDSA:
		return c.signMessageECDSA(message)
	default:
		return "", fmt.Errorf("unsupported key type: %d", keyType)
	}
}

func (c *LightClient) signMessageECDSA(message string) (string, error) {
	signature, err := c.keyManager.Sign([]byte(message), p2.NewPoseidon2())
	return common.Bytes2Hex(signature), err
}

func hashMessage(message string) ([]byte, error) {
	msgInField, err := g.ArrayFromCanonicalLittleEndianBytes([]byte(message))
	if err != nil {
		return nil, fmt.Errorf("failed to convert bytes to field element. message: %s, error: %w", message, err)
	}
	return p2.HashToQuinticExtension(msgInField).ToLittleEndianBytes(), nil
}

// Checks a SignMessage signature of the given key type against an API public key.
func verifyMessage(keyType uint8, publicKeyHex, message, signatureHex string) error {
	publicKey, err := hex.DecodeString(strings.TrimPrefix(publicKeyHex, "0x"))
	if err != nil {
		return fmt.Errorf("invalid public key hex: %w", err)
	}
	signature, err := hex.DecodeString(strings.TrimPrefix(signatureHex, "0x"))
	if err != nil {
		return fmt.Errorf("invalid signature hex: %w", err)
	}
	switch keyType {
	case signer.KeyTypeSchnorr:
		msgHash, err := hashMessage(message)
		if err != nil {
			return err
		}
		return schnorr.Validate(publicKey, msgHash, signature)
	case signer.KeyTypeECDSA:
		return verifyMessageECDSA(publicKey, message, signature)
	default:
		return fmt.Errorf("unsupported key type: %d", keyType)
	}
}

// The ECDSA signer signs the personal_sign digest of the raw message, as 64-byte r || s.
func verifyMessageECDSA(publicKey []byte, message string, signature []byte) error {
	if len(publicKey) != signer.ECDSACompressedPubKeyLength {
		return fmt.Errorf("invalid ecdsa public key length: %d", len(publicKey))
	}
	if len(signature) != signer.ECDSASignatureLength {
		return errors.New("invalid ecdsa signature")
	}
	if !crypto.VerifySignature(publicKey, signer.ECDSASigningHash([]byte(message)), signature) {
		return errors.New("invalid ecdsa signature")
	}
	return nil
}

func (c *LightClient) signMessageSchnorr(message string) (string, error) {
	msgHash, err := hashMessage(message)
	if err != nil {
		return "", err
	}

	signature, err := c.keyManager.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return "", err
	}
	return common.Bytes2Hex(signature), nil
}

func errToJson(err error) map[string]any {
	return map[string]any{
		"error": err.Error(),
	}
}

func getTxResponse(tx interface{}, lighterChainId uint32) map[string]any {
	txInfoBytes, err := json.Marshal(tx)
	if err != nil {
		return errToJson(err)
	}

	var hash []byte
	switch t := tx.(type) {
	case *txtypes.L2ChangePubKeyTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2ChangeECDSAPubKeyTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2CreateSubAccountTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2CreatePublicPoolTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2UpdatePublicPoolTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2CreateOrderTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2CancelOrderTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2CancelAllOrdersTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2ModifyOrderTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2TransferTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2MintSharesTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2BurnSharesTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2UpdateLeverageTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2UpdateAccountConfigTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2UpdateAccountAssetConfigTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2UpdateMarginTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2WithdrawTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2CreateGroupedOrdersTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2UnstakeAssetsTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2StakeAssetsTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2ApproveIntegratorTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.BinaryOptionsOperatorCreateMarketTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.BinaryOptionsOperatorUpdateMarketTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.BinaryOptionsOperatorSettleMarketTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2SetMMPTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2ResetMMPTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2SetRFQTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2SetRFQQuoteTxInfo:
		hash, err = t.Hash(lighterChainId)
	case *txtypes.L2ExecuteRFQTxInfo:
		hash, err = t.Hash(lighterChainId)
	default:
		return errToJson(fmt.Errorf("unknown tx type"))
	}

	if err != nil {
		return errToJson(err)
	}

	return map[string]any{
		"txHash": common.Bytes2Hex(hash),
		"txInfo": string(txInfoBytes),
	}
}

func getHex10FromUint64(value uint64) string {
	v := hexutil.EncodeUint64(value)
	v = strings.Replace(v, "0x", "", 1)

	// Make sure result has fixed bytes
	vBytes := []byte(v)
	if len(vBytes) < 16 {
		toAppend := make([]byte, 16-len(vBytes))
		for i := range toAppend {
			toAppend[i] = 48
		}
		vBytes = append(toAppend, vBytes...)
	}

	return fmt.Sprintf("0x%s", string(vBytes))
}
