package txtypes

import (
	g "github.com/elliottech/poseidon_crypto/field/goldilocks"
	p2 "github.com/elliottech/poseidon_crypto/hash/poseidon2_goldilocks_plonky2"
)

var _ TxInfo = (*L2SetMMPTxInfo)(nil)

// L2SetMMPTxInfo writes the account's market maker protection config for one SystemAsset. It bumps the MMP
// version and unfreezes the account for that SystemAsset. WindowMs == 0 disables MMP.
// Quantity and delta limits are scaled by the system asset's MMPDeltaDecimals, vega limits by its MMPVegaDecimals.
// 0 means the limit is off.
type L2SetMMPTxInfo struct {
	AccountIndex int64
	ApiKeyIndex  uint8

	SystemAssetIndex uint16
	WindowMs         uint32 // rolling window in milliseconds, 0 disables MMP for the system asset
	FrozenTimeMs     uint32 // freeze duration after a trigger, 0 freezes until a reset
	QtyLimit         int64
	NetDeltaLimit    int64
	AbsDeltaLimit    int64
	NetVegaLimit     int64
	AbsVegaLimit     int64

	ExpiredAt  int64
	Nonce      int64
	Sig        []byte
	SignedHash string `json:"-"`

	L2TxAttributes
}

func (txInfo *L2SetMMPTxInfo) GetTxType() uint8 {
	return TxTypeL2SetMMP
}

func (txInfo *L2SetMMPTxInfo) GetTxInfo() (string, error) {
	return getTxInfo(txInfo)
}

func (txInfo *L2SetMMPTxInfo) GetTxHash() string {
	return txInfo.SignedHash
}

func (txInfo *L2SetMMPTxInfo) Validate() error {
	if err := txInfo.L2TxAttributes.Validate(); err != nil {
		return err
	}

	if txInfo.AccountIndex < MinAccountIndex {
		return ErrFromAccountIndexTooLow
	}
	if txInfo.AccountIndex > MaxAccountIndex {
		return ErrFromAccountIndexTooHigh
	}

	if txInfo.ApiKeyIndex < MinApiKeyIndex {
		return ErrApiKeyIndexTooLow
	}
	if txInfo.ApiKeyIndex > MaxApiKeyIndex {
		return ErrApiKeyIndexTooHigh
	}

	if txInfo.SystemAssetIndex < MinSystemAssetIndex || txInfo.SystemAssetIndex > MaxSystemAssetIndex {
		return ErrInvalidSystemAssetIndex
	}

	if txInfo.WindowMs != 0 &&
		(txInfo.WindowMs < MMPMinWindowMs || txInfo.WindowMs > MMPMaxWindowMs) {
		return ErrInvalidMMPWindow
	}
	if txInfo.FrozenTimeMs > MMPMaxFrozenTimeMs {
		return ErrInvalidMMPFrozenTime
	}
	allLimitsOff := true
	for _, limit := range []int64{txInfo.QtyLimit, txInfo.NetDeltaLimit, txInfo.AbsDeltaLimit, txInfo.NetVegaLimit, txInfo.AbsVegaLimit} {
		if limit < 0 || limit > MMPMaxLimit {
			return ErrInvalidMMPLimit
		}
		if limit != 0 {
			allLimitsOff = false
		}
	}
	if txInfo.WindowMs != 0 && allLimitsOff {
		return ErrInvalidMMPLimit
	}

	if txInfo.Nonce < MinNonce {
		return ErrNonceTooLow
	}

	if txInfo.ExpiredAt < 0 || txInfo.ExpiredAt > MaxTimestamp {
		return ErrExpiredAtInvalid
	}

	return nil
}

func (txInfo *L2SetMMPTxInfo) Hash(lighterChainId uint32) (msgHash []byte, err error) {
	elems := make([]g.GoldilocksField, 0, 14)

	elems = append(elems, g.GoldilocksField(lighterChainId))
	elems = append(elems, g.GoldilocksField(TxTypeL2SetMMP))
	elems = append(elems, g.GoldilocksField(txInfo.Nonce))
	elems = append(elems, g.GoldilocksField(txInfo.ExpiredAt))

	elems = append(elems, g.GoldilocksField(txInfo.AccountIndex))
	elems = append(elems, g.GoldilocksField(txInfo.ApiKeyIndex))
	elems = append(elems, g.GoldilocksField(txInfo.SystemAssetIndex))
	elems = append(elems, g.GoldilocksField(txInfo.WindowMs))
	elems = append(elems, g.GoldilocksField(txInfo.FrozenTimeMs))
	elems = append(elems, g.GoldilocksField(txInfo.QtyLimit))
	elems = append(elems, g.GoldilocksField(txInfo.NetDeltaLimit))
	elems = append(elems, g.GoldilocksField(txInfo.AbsDeltaLimit))
	elems = append(elems, g.GoldilocksField(txInfo.NetVegaLimit))
	elems = append(elems, g.GoldilocksField(txInfo.AbsVegaLimit))

	txHash := p2.HashToQuinticExtension(elems)
	return txInfo.L2TxAttributes.AggregateTxHash(txHash)
}
