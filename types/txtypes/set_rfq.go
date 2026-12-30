package txtypes

import (
	g "github.com/elliottech/poseidon_crypto/field/goldilocks"
	p2 "github.com/elliottech/poseidon_crypto/hash/poseidon2_goldilocks_plonky2"
)

var _ TxInfo = (*L2SetRFQTxInfo)(nil)

// RFQLeg is one order book operation of an RFQ package.
// IsAsk is the requester's side when buying the package.
// An unused slot has Size 0 and MarketIndex NilMarketIndex.
type RFQLeg struct {
	MarketIndex int64
	Size        int64
	IsAsk       uint8
}

// L2SetRFQTxInfo sets the account's request for quote, replacing its active one.
// SystemAssetIndex == NilSystemAssetIndex with every slot unused cancels the active RFQ.
// RecipientAccountIndex directs the RFQ to one account, or is NilAccountIndex for an open RFQ or cancel.
type L2SetRFQTxInfo struct {
	AccountIndex int64
	ApiKeyIndex  uint8

	SystemAssetIndex        uint16
	PerpsLegMarketIndex     int64
	PerpsLegSize            int64
	PerpsLegIsAsk           uint8
	SpotLegMarketIndex      int64
	SpotLegSize             int64
	SpotLegIsAsk            uint8
	OptionsLegMarketIndexes [RFQMaxOptionLegs]int64
	OptionsLegSizes         [RFQMaxOptionLegs]int64
	OptionsLegIsAsks        [RFQMaxOptionLegs]uint8
	RecipientAccountIndex   int64
	RFQExpiredAt            int64 // milliseconds, 0 for the longest an RFQ can last and for a cancel

	ExpiredAt  int64
	Nonce      int64
	Sig        []byte
	SignedHash string `json:"-"`

	L2TxAttributes
}

// LegSlots returns the legs in the order they are signed: perps, spot, then the options.
func (txInfo *L2SetRFQTxInfo) LegSlots() [RFQLegCount]RFQLeg {
	var legs [RFQLegCount]RFQLeg
	legs[RFQPerpLegSlot] = RFQLeg{
		MarketIndex: txInfo.PerpsLegMarketIndex, Size: txInfo.PerpsLegSize, IsAsk: txInfo.PerpsLegIsAsk,
	}
	legs[RFQSpotLegSlot] = RFQLeg{
		MarketIndex: txInfo.SpotLegMarketIndex, Size: txInfo.SpotLegSize, IsAsk: txInfo.SpotLegIsAsk,
	}
	for i := range txInfo.OptionsLegSizes {
		legs[RFQFirstOptionLegSlot+i] = RFQLeg{
			MarketIndex: txInfo.OptionsLegMarketIndexes[i], Size: txInfo.OptionsLegSizes[i], IsAsk: txInfo.OptionsLegIsAsks[i],
		}
	}
	return legs
}

// SetLegSlot sets the leg of a slot: RFQPerpLegSlot, RFQSpotLegSlot or an options slot.
func (txInfo *L2SetRFQTxInfo) SetLegSlot(slot int, leg RFQLeg) {
	switch slot {
	case RFQPerpLegSlot:
		txInfo.PerpsLegMarketIndex, txInfo.PerpsLegSize, txInfo.PerpsLegIsAsk = leg.MarketIndex, leg.Size, leg.IsAsk
	case RFQSpotLegSlot:
		txInfo.SpotLegMarketIndex, txInfo.SpotLegSize, txInfo.SpotLegIsAsk = leg.MarketIndex, leg.Size, leg.IsAsk
	default:
		i := slot - RFQFirstOptionLegSlot
		txInfo.OptionsLegMarketIndexes[i], txInfo.OptionsLegSizes[i], txInfo.OptionsLegIsAsks[i] = leg.MarketIndex, leg.Size, leg.IsAsk
	}
}

func (txInfo *L2SetRFQTxInfo) GetTxType() uint8 {
	return TxTypeL2SetRFQ
}

func (txInfo *L2SetRFQTxInfo) GetTxInfo() (string, error) {
	return getTxInfo(txInfo)
}

func (txInfo *L2SetRFQTxInfo) GetTxHash() string {
	return txInfo.SignedHash
}

func (txInfo *L2SetRFQTxInfo) Validate() error {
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

	if txInfo.SystemAssetIndex > MaxSystemAssetIndex {
		return ErrInvalidSystemAssetIndex
	}

	legCount := 0
	legs := txInfo.LegSlots()
	for i, leg := range legs {
		if leg.Size == 0 {
			if leg.MarketIndex != NilMarketIndex || leg.IsAsk != 0 {
				return ErrInvalidRFQLeg
			}
			continue
		}
		legCount++
		if leg.Size < 0 || leg.Size > MaxOrderBaseAmount || leg.IsAsk > 1 {
			return ErrInvalidRFQLeg
		}
		if leg.MarketIndex < MinMarketIndex || leg.MarketIndex > MaxMarketIndex ||
			leg.MarketIndex == NilMarketIndex {
			return ErrInvalidRFQLeg
		}
		for _, other := range legs[:i] {
			if other.Size != 0 && other.MarketIndex == leg.MarketIndex {
				return ErrInvalidRFQLeg
			}
		}
	}
	if (txInfo.SystemAssetIndex == NilSystemAssetIndex) != (legCount == 0) {
		return ErrInvalidRFQLeg
	}

	if txInfo.RecipientAccountIndex != NilAccountIndex {
		if legCount == 0 || txInfo.RecipientAccountIndex == txInfo.AccountIndex ||
			txInfo.RecipientAccountIndex < 0 || txInfo.RecipientAccountIndex > MaxAccountIndex {
			return ErrInvalidRFQRecipient
		}
	}

	if txInfo.RFQExpiredAt < 0 || txInfo.RFQExpiredAt > MaxTimestamp || (legCount == 0 && txInfo.RFQExpiredAt != 0) {
		return ErrInvalidRFQExpiry
	}

	if txInfo.Nonce < MinNonce {
		return ErrNonceTooLow
	}

	if txInfo.ExpiredAt < 0 || txInfo.ExpiredAt > MaxTimestamp {
		return ErrExpiredAtInvalid
	}

	return nil
}

func (txInfo *L2SetRFQTxInfo) Hash(lighterChainId uint32) (msgHash []byte, err error) {
	elems := make([]g.GoldilocksField, 0, 9+3*RFQLegCount)

	elems = append(elems, g.GoldilocksField(lighterChainId))
	elems = append(elems, g.GoldilocksField(TxTypeL2SetRFQ))
	elems = append(elems, g.GoldilocksField(txInfo.Nonce))
	elems = append(elems, g.GoldilocksField(txInfo.ExpiredAt))

	elems = append(elems, g.GoldilocksField(txInfo.AccountIndex))
	elems = append(elems, g.GoldilocksField(txInfo.ApiKeyIndex))
	elems = append(elems, g.GoldilocksField(txInfo.SystemAssetIndex))
	for _, leg := range txInfo.LegSlots() {
		elems = append(elems, g.GoldilocksField(leg.MarketIndex))
		elems = append(elems, g.GoldilocksField(leg.Size))
		elems = append(elems, g.GoldilocksField(leg.IsAsk))
	}
	elems = append(elems, g.GoldilocksField(txInfo.RecipientAccountIndex))
	elems = append(elems, g.GoldilocksField(txInfo.RFQExpiredAt))

	txHash := p2.HashToQuinticExtension(elems)
	return txInfo.L2TxAttributes.AggregateTxHash(txHash)
}
