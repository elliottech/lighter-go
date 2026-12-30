package txtypes

import (
	g "github.com/elliottech/poseidon_crypto/field/goldilocks"
	p2 "github.com/elliottech/poseidon_crypto/hash/poseidon2_goldilocks_plonky2"
)

var _ TxInfo = (*L2SetRFQQuoteTxInfo)(nil)

// L2SetRFQQuoteTxInfo sets the account's quotes on an RFQ, each one a signed USDC amount for the whole package.
// The bid buys the package from the requester: the quoter pays BidAmount (receives when negative).
// The ask sells the package to the requester: the quoter receives AskAmount (pays when negative).
// The transaction overwrites both sides: a side with HasBid/HasAsk 0 removes the account's quote on that side.
type L2SetRFQQuoteTxInfo struct {
	AccountIndex int64
	ApiKeyIndex  uint8

	RFQIndex     int64
	HasBid       uint8
	BidAmount    int64
	BidExpiredAt int64 // milliseconds, 0 for the RFQ's own expiry
	HasAsk       uint8
	AskAmount    int64
	AskExpiredAt int64

	ExpiredAt  int64
	Nonce      int64
	Sig        []byte
	SignedHash string `json:"-"`

	L2TxAttributes
}

func isValidRFQQuoteSide(has uint8, amount, expiredAt int64) bool {
	if has == 0 {
		return amount == 0 && expiredAt == 0
	}
	return has == 1 && amount >= -RFQMaxQuoteAmount && amount <= RFQMaxQuoteAmount && expiredAt >= 0 && expiredAt <= MaxTimestamp
}

func (txInfo *L2SetRFQQuoteTxInfo) GetTxType() uint8 {
	return TxTypeL2SetRFQQuote
}

func (txInfo *L2SetRFQQuoteTxInfo) GetTxInfo() (string, error) {
	return getTxInfo(txInfo)
}

func (txInfo *L2SetRFQQuoteTxInfo) GetTxHash() string {
	return txInfo.SignedHash
}

func (txInfo *L2SetRFQQuoteTxInfo) Validate() error {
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
	if !isValidRFQQuoteSide(txInfo.HasBid, txInfo.BidAmount, txInfo.BidExpiredAt) ||
		!isValidRFQQuoteSide(txInfo.HasAsk, txInfo.AskAmount, txInfo.AskExpiredAt) {
		return ErrInvalidRFQQuote
	}
	if txInfo.HasBid == 1 && txInfo.HasAsk == 1 && txInfo.BidAmount > txInfo.AskAmount {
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

func (txInfo *L2SetRFQQuoteTxInfo) Hash(lighterChainId uint32) (msgHash []byte, err error) {
	elems := make([]g.GoldilocksField, 0, 15)

	elems = append(elems, g.GoldilocksField(lighterChainId))
	elems = append(elems, g.GoldilocksField(TxTypeL2SetRFQQuote))
	elems = append(elems, g.GoldilocksField(txInfo.Nonce))
	elems = append(elems, g.GoldilocksField(txInfo.ExpiredAt))

	elems = append(elems, g.GoldilocksField(txInfo.AccountIndex))
	elems = append(elems, g.GoldilocksField(txInfo.ApiKeyIndex))
	elems = append(elems, g.GoldilocksField(txInfo.RFQIndex))
	// Amounts are signed: they are hashed as a sign bit and an absolute value.
	for _, side := range [2][3]int64{
		{int64(txInfo.HasBid), txInfo.BidAmount, txInfo.BidExpiredAt},
		{int64(txInfo.HasAsk), txInfo.AskAmount, txInfo.AskExpiredAt},
	} {
		isNegative, absAmount := int64(0), side[1]
		if absAmount < 0 {
			isNegative, absAmount = 1, -absAmount
		}
		elems = append(elems, g.GoldilocksField(side[0]))
		elems = append(elems, g.GoldilocksField(isNegative))
		elems = append(elems, g.GoldilocksField(absAmount))
		elems = append(elems, g.GoldilocksField(side[2]))
	}

	txHash := p2.HashToQuinticExtension(elems)
	return txInfo.L2TxAttributes.AggregateTxHash(txHash)
}
