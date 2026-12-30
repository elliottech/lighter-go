package txtypes

import (
	g "github.com/elliottech/poseidon_crypto/field/goldilocks"
	p2 "github.com/elliottech/poseidon_crypto/hash/poseidon2_goldilocks_plonky2"
)

var _ TxInfo = (*L2ExecuteRFQTxInfo)(nil)

// L2ExecuteRFQTxInfo trades the account's RFQ against its best quote.
// IsAsk 0 buys the package from the lowest ask: the requester pays the quoted amount (receives when negative).
// IsAsk 1 sells it to the highest bid: the requester receives the quoted amount (pays when negative).
// With HasLimit 1, LimitAmount is the worst amount the requester accepts.
type L2ExecuteRFQTxInfo struct {
	AccountIndex int64
	ApiKeyIndex  uint8

	RFQIndex    int64
	IsAsk       uint8
	HasLimit    uint8
	LimitAmount int64

	ExpiredAt  int64
	Nonce      int64
	Sig        []byte
	SignedHash string `json:"-"`

	L2TxAttributes
}

func (txInfo *L2ExecuteRFQTxInfo) GetTxType() uint8 {
	return TxTypeL2ExecuteRFQ
}

func (txInfo *L2ExecuteRFQTxInfo) GetTxInfo() (string, error) {
	return getTxInfo(txInfo)
}

func (txInfo *L2ExecuteRFQTxInfo) GetTxHash() string {
	return txInfo.SignedHash
}

func (txInfo *L2ExecuteRFQTxInfo) Validate() error {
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

	if txInfo.RFQIndex < MinRFQIndex || txInfo.RFQIndex > MaxRFQIndex {
		return ErrInvalidRFQIndex
	}
	if txInfo.IsAsk > 1 {
		return ErrIsAskInvalid
	}
	if !isValidRFQQuoteSide(txInfo.HasLimit, txInfo.LimitAmount, 0) {
		return ErrInvalidRFQQuote
	}

	if txInfo.Nonce < MinNonce {
		return ErrNonceTooLow
	}

	if txInfo.ExpiredAt < 0 || txInfo.ExpiredAt > MaxTimestamp {
		return ErrExpiredAtInvalid
	}

	return nil
}

func (txInfo *L2ExecuteRFQTxInfo) Hash(lighterChainId uint32) (msgHash []byte, err error) {
	elems := make([]g.GoldilocksField, 0, 11)

	elems = append(elems, g.GoldilocksField(lighterChainId))
	elems = append(elems, g.GoldilocksField(TxTypeL2ExecuteRFQ))
	elems = append(elems, g.GoldilocksField(txInfo.Nonce))
	elems = append(elems, g.GoldilocksField(txInfo.ExpiredAt))

	elems = append(elems, g.GoldilocksField(txInfo.AccountIndex))
	elems = append(elems, g.GoldilocksField(txInfo.ApiKeyIndex))
	elems = append(elems, g.GoldilocksField(txInfo.RFQIndex))
	elems = append(elems, g.GoldilocksField(txInfo.IsAsk))
	// The amount is signed: it is hashed as a sign bit and an absolute value.
	isNegative, absAmount := int64(0), txInfo.LimitAmount
	if absAmount < 0 {
		isNegative, absAmount = 1, -absAmount
	}
	elems = append(elems, g.GoldilocksField(txInfo.HasLimit))
	elems = append(elems, g.GoldilocksField(isNegative))
	elems = append(elems, g.GoldilocksField(absAmount))

	txHash := p2.HashToQuinticExtension(elems)
	return txInfo.L2TxAttributes.AggregateTxHash(txHash)
}
