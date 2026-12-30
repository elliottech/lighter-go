package types

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/elliottech/lighter-go/signer"
	g "github.com/elliottech/poseidon_crypto/field/goldilocks"
	gFp5 "github.com/elliottech/poseidon_crypto/field/goldilocks_quintic_extension"
	p2 "github.com/elliottech/poseidon_crypto/hash/poseidon2_goldilocks"
	ethCommon "github.com/ethereum/go-ethereum/common"

	"github.com/elliottech/lighter-go/types/txtypes"
)

type TransactOpts struct {
	FromAccountIndex *int64
	ApiKeyIndex      *uint8
	ExpiredAt        int64
	Nonce            *int64
	TxAttributes     *L2TxAttributes
	DryRun           bool
}

type L2TxAttributes struct {
	IntegratorAccountIndex         *int64
	IntegratorTakerFee             *uint32
	IntegratorMakerFee             *uint32
	SkipNonce                      *uint8
	CancelAllMarketIndex           *int64
	SelfTradeBehaviorMode          *uint8
	SelfTradeEqualityMode          *uint8
	OrderVersion                   *int64
	RevokePubKeyWithoutL1Signature *uint8
	IsMMP                          *uint8
}

func (attr *L2TxAttributes) IsEmpty() bool {
	return attr == nil ||
		(attr.IntegratorAccountIndex == nil &&
			attr.IntegratorTakerFee == nil &&
			attr.IntegratorMakerFee == nil &&
			attr.SkipNonce == nil &&
			attr.CancelAllMarketIndex == nil &&
			attr.SelfTradeBehaviorMode == nil &&
			attr.SelfTradeEqualityMode == nil &&
			attr.OrderVersion == nil &&
			attr.RevokePubKeyWithoutL1Signature == nil &&
			attr.IsMMP == nil)
}

type PublicKey = gFp5.Element

type ChangePubKeyReq struct {
	PubKey *[signer.SchnorrPubKeyLength]byte
}

func ChangePubKeyReqFromBytes(pubKeyBytes []byte) *ChangePubKeyReq {
	var pubKey [signer.SchnorrPubKeyLength]byte
	copy(pubKey[:], pubKeyBytes)
	return &ChangePubKeyReq{PubKey: &pubKey}
}

type ChangeECDSAPubKeyReq struct {
	PubKey *[signer.ECDSACompressedPubKeyLength]byte
}

func ChangeECDSAPubKeyReqFromBytes(pubKeyBytes []byte) *ChangeECDSAPubKeyReq {
	var pubKey [signer.ECDSACompressedPubKeyLength]byte
	copy(pubKey[:], pubKeyBytes)
	return &ChangeECDSAPubKeyReq{PubKey: &pubKey}
}

type ApproveIntegratorTxReq struct {
	IntegratorAccountIndex int64
	MaxPerpsTakerFee       uint32
	MaxPerpsMakerFee       uint32
	MaxSpotTakerFee        uint32
	MaxSpotMakerFee        uint32
	ApprovalExpiry         int64
}

type TransferTxReq struct {
	ToAccountIndex int64
	AssetIndex     int16
	FromRouteType  uint8
	ToRouteType    uint8
	Amount         int64
	USDCFee        int64
	Memo           [32]byte
}

type WithdrawTxReq struct {
	AssetIndex int16
	RouteType  uint8
	Amount     uint64
}

type CreateOrderTxReq struct {
	MarketIndex      int64
	ClientOrderIndex int64
	BaseAmount       int64
	Price            uint32
	IsAsk            uint8
	Type             uint8
	TimeInForce      uint8
	ReduceOnly       uint8
	TriggerPrice     uint32
	OrderExpiry      int64
}

type CreateGroupedOrdersTxReq struct {
	GroupingType uint8
	Orders       []*CreateOrderTxReq
}

type ModifyOrderTxReq struct {
	MarketIndex  int64
	Index        int64
	BaseAmount   int64
	Price        uint32
	TriggerPrice uint32
}

type CancelOrderTxReq struct {
	MarketIndex int64
	Index       int64
}

type CancelAllOrdersTxReq struct {
	TimeInForce uint8
	Time        int64
}

type StakeAssetsTxReq struct {
	StakingPoolIndex int64
	ShareAmount      int64
}

type UnstakeAssetsTxReq struct {
	StakingPoolIndex int64
	ShareAmount      int64
}

type CreatePublicPoolTxReq struct {
	OperatorFee          int64
	InitialTotalShares   int64
	MinOperatorShareRate uint16
}

type UpdatePublicPoolTxReq struct {
	PublicPoolIndex      int64
	Status               uint8
	OperatorFee          int64
	MinOperatorShareRate uint16
}

type MintSharesTxReq struct {
	PublicPoolIndex int64
	ShareAmount     int64
}

type BurnSharesTxReq struct {
	PublicPoolIndex int64
	ShareAmount     int64
}

type UpdateLeverageTxReq struct {
	MarketIndex           int64
	InitialMarginFraction uint16
	MarginMode            uint8
}

type UpdateMarginTxReq struct {
	MarketIndex int64
	USDCAmount  int64
	Direction   uint8
}

// SetMMPTxReq sets the market maker protection config of one system asset.
// Quantity and delta limits are integers scaled by 10^MMPDeltaDecimals of the system asset.
// Vega limits are scaled by 10^MMPVegaDecimals.
type SetMMPTxReq struct {
	SystemAssetIndex uint16
	WindowMs         uint32
	FrozenTimeMs     uint32
	QtyLimit         int64
	NetDeltaLimit    int64
	AbsDeltaLimit    int64
	NetVegaLimit     int64
	AbsVegaLimit     int64
}

type ResetMMPTxReq struct {
	SystemAssetIndex uint16
}

// RFQLegReq is one order book operation of an RFQ package.
// IsAsk is the requester's side when buying the package.
type RFQLegReq struct {
	MarketIndex int64
	Size        int64
	IsAsk       uint8
}

// SetRFQTxReq sets the account's request for quote, replacing the active one.
// A nil request, or one without legs, cancels the active RFQ.
// RecipientAccountIndex directs the RFQ to one account; nil lets anyone quote.
// RFQExpiredAt is when the RFQ expires in milliseconds; 0 lasts as long as an RFQ can.
type SetRFQTxReq struct {
	SystemAssetIndex      uint16
	PerpLeg               *RFQLegReq
	SpotLeg               *RFQLegReq
	OptionLegs            []RFQLegReq
	RecipientAccountIndex *int64
	RFQExpiredAt          int64
}

// SetRFQQuoteTxReq sets the account's quotes on an RFQ, signed USDC amounts for the whole package.
// A nil amount removes the quote on that side.
// BidExpiredAt/AskExpiredAt is in milliseconds; 0 lasts as long as the RFQ.
type SetRFQQuoteTxReq struct {
	RFQIndex     int64
	BidAmount    *int64
	BidExpiredAt int64
	AskAmount    *int64
	AskExpiredAt int64
}

// ExecuteRFQTxReq trades the account's RFQ against its best quote.
// IsAsk 0 buys from the lowest ask, IsAsk 1 sells to the highest bid.
// LimitAmount is the worst signed USDC amount accepted; nil accepts any.
type ExecuteRFQTxReq struct {
	RFQIndex    int64
	IsAsk       uint8
	LimitAmount *int64
}

// BinaryOptionsOperatorCreateMarketTxReq creates a binary options market with USDC as base and quote asset.
// SizeExtensionMultiplier and QuoteExtensionMultiplier are derived from SizeDecimals, PriceDecimals and SettlementCap.
type BinaryOptionsOperatorCreateMarketTxReq struct {
	MarketSlot       int16
	StartTimestampMs int64
	EndTimestampMs   int64

	// SettlementCap is the maximum settlement value of a share in price ticks.
	SettlementCap uint32
	// SettlementType is txtypes.BinaryOptionsSettlementTypeDiscrete or txtypes.BinaryOptionsSettlementTypeContinuous.
	SettlementType    uint8
	DefaultPrice      uint32
	TakerFee          uint32
	MakerFee          uint32
	MinBaseAmount     int64
	MinQuoteAmount    int64
	OrderQuoteLimit   int64
	OpenInterestLimit int64
	IsFrozen          uint8

	Symbol        string
	SizeDecimals  uint8
	PriceDecimals uint8
}

type BinaryOptionsOperatorSettleMarketTxReq struct {
	MarketSlot      int16
	MarketIndex     int64
	SettlementPrice uint32
	IsRefund        uint8
}

type BinaryOptionsOperatorUpdateMarketTxReq struct {
	MarketSlot       int16
	MarketIndex      int64
	StartTimestampMs int64
	EndTimestampMs   int64

	TakerFee          uint32
	MakerFee          uint32
	LiquidationFee    uint32 // only applies to perps markets; must be zero for spot and binary options markets
	MinBaseAmount     int64
	MinQuoteAmount    int64
	OrderQuoteLimit   int64
	OpenInterestLimit int64
	IsFrozen          uint8
}

type UpdateAccountConfigTxReq struct {
	AccountTradingMode uint8
}

type UpdateAccountAssetConfigTxReq struct {
	AssetIndex      int16
	AssetMarginMode uint8
}

func ConstructAuthToken(key signer.Signer, deadline time.Time, ops *TransactOpts) (string, error) {
	if ops.FromAccountIndex == nil {
		return "", fmt.Errorf("missing FromAccountIndex")
	}
	if ops.ApiKeyIndex == nil {
		return "", fmt.Errorf("missing ApiKeyIndex")
	}
	message := fmt.Sprintf("%v:%v:%v", deadline.Unix(), *ops.FromAccountIndex, *ops.ApiKeyIndex)

	msgHash := []byte(message)
	if km, ok := key.(signer.KeyManager); !ok || km.KeyType() == signer.KeyTypeSchnorr {
		msgInField, err := g.ArrayFromCanonicalLittleEndianBytes(msgHash)
		if err != nil {
			return "", fmt.Errorf("failed to convert bytes to field element. message: %s, error: %w", message, err)
		}
		msgHash = p2.HashToQuinticExtension(msgInField).ToLittleEndianBytes()
	}

	signatureBytes, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return "", err
	}
	signature := ethCommon.Bytes2Hex(signatureBytes)

	return fmt.Sprintf("%v:%v", message, signature), err
}

func ConstructL2TxAttributes(attr *L2TxAttributes) txtypes.L2TxAttributes {
	if attr.IsEmpty() {
		return nil
	}
	l2TxAttributes := txtypes.L2TxAttributes{}
	if attr.IntegratorAccountIndex != nil {
		l2TxAttributes[txtypes.AttributeTypeIntegratorAccountIndex] = int64(*attr.IntegratorAccountIndex)
	}
	if attr.IntegratorTakerFee != nil {
		l2TxAttributes[txtypes.AttributeTypeIntegratorTakerFee] = int64(*attr.IntegratorTakerFee)
	}
	if attr.IntegratorMakerFee != nil {
		l2TxAttributes[txtypes.AttributeTypeIntegratorMakerFee] = int64(*attr.IntegratorMakerFee)
	}
	if attr.SkipNonce != nil {
		l2TxAttributes[txtypes.AttributeTypeSkipTxNonce] = int64(*attr.SkipNonce)
	}
	if attr.CancelAllMarketIndex != nil {
		l2TxAttributes[txtypes.AttributeTypeCancelAllMarketIndex] = int64(*attr.CancelAllMarketIndex)
	}
	if attr.SelfTradeBehaviorMode != nil {
		l2TxAttributes[txtypes.AttributeTypeSelfTradeBehaviorMode] = int64(*attr.SelfTradeBehaviorMode)
	}
	if attr.SelfTradeEqualityMode != nil {
		l2TxAttributes[txtypes.AttributeTypeSelfTradeEqualityMode] = int64(*attr.SelfTradeEqualityMode)
	}
	if attr.OrderVersion != nil {
		l2TxAttributes[txtypes.AttributeTypeOrderOrderVersion] = int64(*attr.OrderVersion)
	}
	if attr.RevokePubKeyWithoutL1Signature != nil {
		l2TxAttributes[txtypes.AttributeTypeRevokePubKeyWithoutL1Signature] = int64(*attr.RevokePubKeyWithoutL1Signature)
	}
	if attr.IsMMP != nil {
		l2TxAttributes[txtypes.AttributeTypeIsMMP] = int64(*attr.IsMMP)
	}
	return l2TxAttributes
}

func ConstructChangePubKeyTx(key signer.KeyManager, lighterChainId uint32, tx *ChangePubKeyReq, ops *TransactOpts) (*txtypes.L2ChangePubKeyTxInfo, error) {
	if key != nil && key.KeyType() != signer.KeyTypeSchnorr {
		return nil, fmt.Errorf("key must be of type Schnorr to sign ChangePubKeyTx")
	}

	convertedTx := ConvertChangePubKeyTx(tx, key, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}
	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)

	if key != nil {
		signature, err := key.Sign(msgHash, p2.NewPoseidon2())
		if err != nil {
			return nil, err
		}
		convertedTx.Sig = signature
	}

	return convertedTx, nil
}

// The tx is signed by the key it installs, so `key` must be the ECDSA key manager of `tx.PubKey`.
func ConstructChangeECDSAPubKeyTx(key signer.KeyManager, lighterChainId uint32, tx *ChangeECDSAPubKeyReq, ops *TransactOpts) (*txtypes.L2ChangeECDSAPubKeyTxInfo, error) {
	if key != nil && key.KeyType() != signer.KeyTypeECDSA {
		return nil, fmt.Errorf("key manager must be of type ECDSA to sign ChangeECDSAPubKeyTx")
	}

	convertedTx := ConvertChangeECDSAPubKeyTx(tx, key, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}
	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)

	if key != nil {
		signature, err := key.Sign(msgHash, p2.NewPoseidon2())
		if err != nil {
			return nil, err
		}
		convertedTx.Sig = signature
	}

	return convertedTx, nil
}

func ConstructCreateSubAccountTx(key signer.Signer, lighterChainId uint32, ops *TransactOpts) (*txtypes.L2CreateSubAccountTxInfo, error) {
	convertedTx := ConvertCreateSubAccountTx(ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructCreatePublicPoolTx(key signer.Signer, lighterChainId uint32, tx *CreatePublicPoolTxReq, ops *TransactOpts) (*txtypes.L2CreatePublicPoolTxInfo, error) {
	convertedTx := ConvertCreatePublicPoolTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructUpdatePublicPoolTx(key signer.Signer, lighterChainId uint32, tx *UpdatePublicPoolTxReq, ops *TransactOpts) (*txtypes.L2UpdatePublicPoolTxInfo, error) {
	convertedTx := ConvertUpdatePublicPoolTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructWithdrawTx(key signer.Signer, lighterChainId uint32, tx *WithdrawTxReq, ops *TransactOpts) (*txtypes.L2WithdrawTxInfo, error) {
	convertedTx := ConvertWithdrawTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructCreateOrderTx(key signer.Signer, lighterChainId uint32, tx *CreateOrderTxReq, ops *TransactOpts) (*txtypes.L2CreateOrderTxInfo, error) {
	convertedTx := ConvertCreateOrderTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructL2CreateGroupedOrdersTx(key signer.Signer, lighterChainId uint32, tx *CreateGroupedOrdersTxReq, ops *TransactOpts) (*txtypes.L2CreateGroupedOrdersTxInfo, error) {
	convertedTx := ConvertCreateGroupedOrdersTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructL2CancelOrderTx(key signer.Signer, lighterChainId uint32, tx *CancelOrderTxReq, ops *TransactOpts) (*txtypes.L2CancelOrderTxInfo, error) {
	convertedTx := ConvertCancelOrderTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructL2ModifyOrderTx(key signer.Signer, lighterChainId uint32, tx *ModifyOrderTxReq, ops *TransactOpts) (*txtypes.L2ModifyOrderTxInfo, error) {
	convertedTx := ConvertModifyOrderTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructStakeAssetsTx(key signer.Signer, lighterChainId uint32, tx *StakeAssetsTxReq, ops *TransactOpts) (*txtypes.L2StakeAssetsTxInfo, error) {
	convertedTx := ConvertStakeAssetsTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructUnstakeAssetsTx(key signer.Signer, lighterChainId uint32, tx *UnstakeAssetsTxReq, ops *TransactOpts) (*txtypes.L2UnstakeAssetsTxInfo, error) {
	convertedTx := ConvertUnstakeAssetsTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructL2CancelAllOrdersTx(key signer.Signer, lighterChainId uint32, tx *CancelAllOrdersTxReq, ops *TransactOpts) (*txtypes.L2CancelAllOrdersTxInfo, error) {
	convertedTx := ConvertCancelAllOrdersTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructApproveIntegratorTx(key signer.Signer, lighterChainId uint32, tx *ApproveIntegratorTxReq,
	ops *TransactOpts) (*txtypes.L2ApproveIntegratorTxInfo, error) {
	convertedTx := ConvertApproveIntegratorTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructTransferTx(key signer.Signer, lighterChainId uint32, tx *TransferTxReq, ops *TransactOpts) (*txtypes.L2TransferTxInfo, error) {
	convertedTx := ConvertTransferTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructMintSharesTx(key signer.Signer, lighterChainId uint32, tx *MintSharesTxReq, ops *TransactOpts) (*txtypes.L2MintSharesTxInfo, error) {
	convertedTx := ConvertMintSharesTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructBurnSharesTx(key signer.Signer, lighterChainId uint32, tx *BurnSharesTxReq, ops *TransactOpts) (*txtypes.L2BurnSharesTxInfo, error) {
	convertedTx := ConvertBurnSharesTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructUpdateLeverageTx(key signer.Signer, lighterChainId uint32, tx *UpdateLeverageTxReq, ops *TransactOpts) (*txtypes.L2UpdateLeverageTxInfo, error) {
	convertedTx := ConvertUpdateLeverageTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructBinaryOptionsOperatorCreateMarketTx(key signer.Signer, lighterChainId uint32, tx *BinaryOptionsOperatorCreateMarketTxReq, ops *TransactOpts) (*txtypes.BinaryOptionsOperatorCreateMarketTxInfo, error) {
	convertedTx := ConvertBinaryOptionsOperatorCreateMarketTx(tx, ops)
	if len(tx.Symbol) >= len(convertedTx.Symbol) || !utf8.ValidString(tx.Symbol) {
		return nil, txtypes.ErrInvalidMarketSymbol
	}
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructBinaryOptionsOperatorSettleMarketTx(key signer.Signer, lighterChainId uint32, tx *BinaryOptionsOperatorSettleMarketTxReq, ops *TransactOpts) (*txtypes.BinaryOptionsOperatorSettleMarketTxInfo, error) {
	convertedTx := ConvertBinaryOptionsOperatorSettleMarketTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructBinaryOptionsOperatorUpdateMarketTx(key signer.Signer, lighterChainId uint32, tx *BinaryOptionsOperatorUpdateMarketTxReq, ops *TransactOpts) (*txtypes.BinaryOptionsOperatorUpdateMarketTxInfo, error) {
	convertedTx := ConvertBinaryOptionsOperatorUpdateMarketTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructUpdateMarginTx(key signer.Signer, lighterChainId uint32, tx *UpdateMarginTxReq, ops *TransactOpts) (*txtypes.L2UpdateMarginTxInfo, error) {
	convertedTx := ConvertUpdateMarginTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructSetMMPTx(key signer.Signer, lighterChainId uint32, tx *SetMMPTxReq, ops *TransactOpts) (*txtypes.L2SetMMPTxInfo, error) {
	convertedTx := ConvertSetMMPTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructResetMMPTx(key signer.Signer, lighterChainId uint32, tx *ResetMMPTxReq, ops *TransactOpts) (*txtypes.L2ResetMMPTxInfo, error) {
	convertedTx := ConvertResetMMPTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructSetRFQTx(key signer.Signer, lighterChainId uint32, tx *SetRFQTxReq, ops *TransactOpts) (*txtypes.L2SetRFQTxInfo, error) {
	convertedTx, err := ConvertSetRFQTx(tx, ops)
	if err != nil {
		return nil, err
	}
	if err := convertedTx.Validate(); err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructSetRFQQuoteTx(key signer.Signer, lighterChainId uint32, tx *SetRFQQuoteTxReq, ops *TransactOpts) (*txtypes.L2SetRFQQuoteTxInfo, error) {
	convertedTx := ConvertSetRFQQuoteTx(tx, ops)
	if err := convertedTx.Validate(); err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructExecuteRFQTx(key signer.Signer, lighterChainId uint32, tx *ExecuteRFQTxReq, ops *TransactOpts) (*txtypes.L2ExecuteRFQTxInfo, error) {
	convertedTx := ConvertExecuteRFQTx(tx, ops)
	if err := convertedTx.Validate(); err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructUpdateAccountConfigTx(key signer.Signer, lighterChainId uint32, tx *UpdateAccountConfigTxReq, ops *TransactOpts) (*txtypes.L2UpdateAccountConfigTxInfo, error) {
	convertedTx := ConvertUpdateAccountConfigTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConstructUpdateAccountAssetConfigTx(key signer.Signer, lighterChainId uint32, tx *UpdateAccountAssetConfigTxReq, ops *TransactOpts) (*txtypes.L2UpdateAccountAssetConfigTxInfo, error) {
	convertedTx := ConvertUpdateAccountAssetConfigTx(tx, ops)
	err := convertedTx.Validate()
	if err != nil {
		return nil, err
	}

	msgHash, err := convertedTx.Hash(lighterChainId)
	if err != nil {
		return nil, err
	}

	signature, err := key.Sign(msgHash, p2.NewPoseidon2())
	if err != nil {
		return nil, err
	}

	convertedTx.SignedHash = ethCommon.Bytes2Hex(msgHash)
	convertedTx.Sig = signature
	return convertedTx, nil
}

func ConvertApproveIntegratorTx(tx *ApproveIntegratorTxReq, ops *TransactOpts) *txtypes.L2ApproveIntegratorTxInfo {
	return &txtypes.L2ApproveIntegratorTxInfo{
		IntegratorAccountIndex: tx.IntegratorAccountIndex,
		MaxPerpsTakerFee:       tx.MaxPerpsTakerFee,
		MaxPerpsMakerFee:       tx.MaxPerpsMakerFee,
		MaxSpotTakerFee:        tx.MaxSpotTakerFee,
		MaxSpotMakerFee:        tx.MaxSpotMakerFee,
		ApprovalExpiry:         tx.ApprovalExpiry,
		AccountIndex:           *ops.FromAccountIndex,
		ApiKeyIndex:            *ops.ApiKeyIndex,
		ExpiredAt:              ops.ExpiredAt,
		Nonce:                  *ops.Nonce,
		L2TxAttributes:         ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertTransferTx(tx *TransferTxReq, ops *TransactOpts) *txtypes.L2TransferTxInfo {
	return &txtypes.L2TransferTxInfo{
		FromAccountIndex: *ops.FromAccountIndex,
		ApiKeyIndex:      *ops.ApiKeyIndex,
		ToAccountIndex:   tx.ToAccountIndex,
		AssetIndex:       tx.AssetIndex,
		FromRouteType:    tx.FromRouteType,
		ToRouteType:      tx.ToRouteType,
		Amount:           tx.Amount,
		USDCFee:          tx.USDCFee,
		Memo:             tx.Memo,
		ExpiredAt:        ops.ExpiredAt,
		Nonce:            *ops.Nonce,
		L2TxAttributes:   ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertCreateOrderTx(tx *CreateOrderTxReq, ops *TransactOpts) *txtypes.L2CreateOrderTxInfo {
	return &txtypes.L2CreateOrderTxInfo{
		AccountIndex: *ops.FromAccountIndex,
		ApiKeyIndex:  *ops.ApiKeyIndex,
		OrderInfo: &txtypes.OrderInfo{
			MarketIndex:      tx.MarketIndex,
			ClientOrderIndex: tx.ClientOrderIndex,
			BaseAmount:       tx.BaseAmount,
			Price:            tx.Price,
			IsAsk:            tx.IsAsk,
			Type:             tx.Type,
			TimeInForce:      tx.TimeInForce,
			ReduceOnly:       tx.ReduceOnly,
			TriggerPrice:     tx.TriggerPrice,
			OrderExpiry:      tx.OrderExpiry,
		},
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertCreateGroupedOrdersTx(tx *CreateGroupedOrdersTxReq, ops *TransactOpts) *txtypes.L2CreateGroupedOrdersTxInfo {
	ret := &txtypes.L2CreateGroupedOrdersTxInfo{
		AccountIndex:   *ops.FromAccountIndex,
		ApiKeyIndex:    *ops.ApiKeyIndex,
		GroupingType:   tx.GroupingType,
		Orders:         []*txtypes.OrderInfo{},
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}

	for _, order := range tx.Orders {
		ret.Orders = append(ret.Orders, &txtypes.OrderInfo{
			MarketIndex:      order.MarketIndex,
			ClientOrderIndex: order.ClientOrderIndex,
			BaseAmount:       order.BaseAmount,
			Price:            order.Price,
			IsAsk:            order.IsAsk,
			Type:             order.Type,
			TimeInForce:      order.TimeInForce,
			ReduceOnly:       order.ReduceOnly,
			TriggerPrice:     order.TriggerPrice,
			OrderExpiry:      order.OrderExpiry,
		})
	}
	return ret
}

func ConvertCancelOrderTx(tx *CancelOrderTxReq, ops *TransactOpts) *txtypes.L2CancelOrderTxInfo {
	return &txtypes.L2CancelOrderTxInfo{
		AccountIndex:   *ops.FromAccountIndex,
		ApiKeyIndex:    *ops.ApiKeyIndex,
		MarketIndex:    tx.MarketIndex,
		Index:          tx.Index,
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertModifyOrderTx(tx *ModifyOrderTxReq, ops *TransactOpts) *txtypes.L2ModifyOrderTxInfo {
	return &txtypes.L2ModifyOrderTxInfo{
		AccountIndex:   *ops.FromAccountIndex,
		ApiKeyIndex:    *ops.ApiKeyIndex,
		MarketIndex:    tx.MarketIndex,
		Index:          tx.Index,
		BaseAmount:     tx.BaseAmount,
		Price:          tx.Price,
		TriggerPrice:   tx.TriggerPrice,
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertCancelAllOrdersTx(tx *CancelAllOrdersTxReq, ops *TransactOpts) *txtypes.L2CancelAllOrdersTxInfo {
	return &txtypes.L2CancelAllOrdersTxInfo{
		AccountIndex:   *ops.FromAccountIndex,
		ApiKeyIndex:    *ops.ApiKeyIndex,
		TimeInForce:    tx.TimeInForce,
		Time:           tx.Time,
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertWithdrawTx(tx *WithdrawTxReq, ops *TransactOpts) *txtypes.L2WithdrawTxInfo {
	return &txtypes.L2WithdrawTxInfo{
		FromAccountIndex: *ops.FromAccountIndex,
		ApiKeyIndex:      *ops.ApiKeyIndex,
		AssetIndex:       tx.AssetIndex,
		RouteType:        tx.RouteType,
		Amount:           tx.Amount,
		ExpiredAt:        ops.ExpiredAt,
		Nonce:            *ops.Nonce,
		L2TxAttributes:   ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertChangePubKeyTx(tx *ChangePubKeyReq, key signer.KeyManager, ops *TransactOpts) *txtypes.L2ChangePubKeyTxInfo {
	t := &txtypes.L2ChangePubKeyTxInfo{
		AccountIndex:   *ops.FromAccountIndex,
		ApiKeyIndex:    *ops.ApiKeyIndex,
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}
	if tx.PubKey != nil {
		t.PubKey = *tx.PubKey
	} else if key != nil {
		copy(t.PubKey[:], key.PubKeyBytes())
	}
	return t
}

func ConvertChangeECDSAPubKeyTx(tx *ChangeECDSAPubKeyReq, key signer.KeyManager, ops *TransactOpts) *txtypes.L2ChangeECDSAPubKeyTxInfo {
	t := &txtypes.L2ChangeECDSAPubKeyTxInfo{
		AccountIndex:   *ops.FromAccountIndex,
		ApiKeyIndex:    *ops.ApiKeyIndex,
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}
	if tx.PubKey != nil {
		t.PubKey = *tx.PubKey
	} else if key != nil {
		copy(t.PubKey[:], key.PubKeyBytes())
	}
	return t
}

func ConvertCreateSubAccountTx(ops *TransactOpts) *txtypes.L2CreateSubAccountTxInfo {
	return &txtypes.L2CreateSubAccountTxInfo{
		AccountIndex:   *ops.FromAccountIndex,
		ApiKeyIndex:    *ops.ApiKeyIndex,
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertStakeAssetsTx(tx *StakeAssetsTxReq, ops *TransactOpts) *txtypes.L2StakeAssetsTxInfo {
	return &txtypes.L2StakeAssetsTxInfo{
		AccountIndex:     *ops.FromAccountIndex,
		ApiKeyIndex:      *ops.ApiKeyIndex,
		StakingPoolIndex: tx.StakingPoolIndex,
		ShareAmount:      tx.ShareAmount,
		ExpiredAt:        ops.ExpiredAt,
		Nonce:            *ops.Nonce,
		L2TxAttributes:   ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertUnstakeAssetsTx(tx *UnstakeAssetsTxReq, ops *TransactOpts) *txtypes.L2UnstakeAssetsTxInfo {
	return &txtypes.L2UnstakeAssetsTxInfo{
		AccountIndex:     *ops.FromAccountIndex,
		ApiKeyIndex:      *ops.ApiKeyIndex,
		StakingPoolIndex: tx.StakingPoolIndex,
		ShareAmount:      tx.ShareAmount,
		ExpiredAt:        ops.ExpiredAt,
		Nonce:            *ops.Nonce,
		L2TxAttributes:   ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertCreatePublicPoolTx(tx *CreatePublicPoolTxReq, ops *TransactOpts) *txtypes.L2CreatePublicPoolTxInfo {
	return &txtypes.L2CreatePublicPoolTxInfo{
		AccountIndex:         *ops.FromAccountIndex,
		ApiKeyIndex:          *ops.ApiKeyIndex,
		OperatorFee:          tx.OperatorFee,
		InitialTotalShares:   tx.InitialTotalShares,
		MinOperatorShareRate: tx.MinOperatorShareRate,
		ExpiredAt:            ops.ExpiredAt,
		Nonce:                *ops.Nonce,
		L2TxAttributes:       ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertUpdatePublicPoolTx(tx *UpdatePublicPoolTxReq, ops *TransactOpts) *txtypes.L2UpdatePublicPoolTxInfo {
	return &txtypes.L2UpdatePublicPoolTxInfo{
		AccountIndex:         *ops.FromAccountIndex,
		ApiKeyIndex:          *ops.ApiKeyIndex,
		PublicPoolIndex:      tx.PublicPoolIndex,
		Status:               tx.Status,
		OperatorFee:          tx.OperatorFee,
		MinOperatorShareRate: tx.MinOperatorShareRate,
		ExpiredAt:            ops.ExpiredAt,
		Nonce:                *ops.Nonce,
		L2TxAttributes:       ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertMintSharesTx(tx *MintSharesTxReq, ops *TransactOpts) *txtypes.L2MintSharesTxInfo {
	return &txtypes.L2MintSharesTxInfo{
		AccountIndex:    *ops.FromAccountIndex,
		ApiKeyIndex:     *ops.ApiKeyIndex,
		PublicPoolIndex: tx.PublicPoolIndex,
		ShareAmount:     tx.ShareAmount,
		ExpiredAt:       ops.ExpiredAt,
		Nonce:           *ops.Nonce,
		L2TxAttributes:  ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertBurnSharesTx(tx *BurnSharesTxReq, ops *TransactOpts) *txtypes.L2BurnSharesTxInfo {
	return &txtypes.L2BurnSharesTxInfo{
		AccountIndex:    *ops.FromAccountIndex,
		ApiKeyIndex:     *ops.ApiKeyIndex,
		PublicPoolIndex: tx.PublicPoolIndex,
		ShareAmount:     tx.ShareAmount,
		ExpiredAt:       ops.ExpiredAt,
		Nonce:           *ops.Nonce,
		L2TxAttributes:  ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertUpdateLeverageTx(tx *UpdateLeverageTxReq, ops *TransactOpts) *txtypes.L2UpdateLeverageTxInfo {
	return &txtypes.L2UpdateLeverageTxInfo{
		AccountIndex:          *ops.FromAccountIndex,
		ApiKeyIndex:           *ops.ApiKeyIndex,
		MarketIndex:           tx.MarketIndex,
		InitialMarginFraction: tx.InitialMarginFraction,
		MarginMode:            tx.MarginMode,
		ExpiredAt:             ops.ExpiredAt,
		Nonce:                 *ops.Nonce,
		L2TxAttributes:        ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertBinaryOptionsOperatorCreateMarketTx(tx *BinaryOptionsOperatorCreateMarketTxReq, ops *TransactOpts) *txtypes.BinaryOptionsOperatorCreateMarketTxInfo {
	var symbol [32]byte
	copy(symbol[:], tx.Symbol)

	quoteExtensionMultiplier := binaryOptionsQuoteExtensionMultiplier(tx.SizeDecimals, tx.PriceDecimals)

	return &txtypes.BinaryOptionsOperatorCreateMarketTxInfo{
		AccountIndex:             *ops.FromAccountIndex,
		ApiKeyIndex:              *ops.ApiKeyIndex,
		MarketSlot:               tx.MarketSlot,
		MarketType:               txtypes.MarketTypeBinaryOptions,
		BaseAssetId:              int16(txtypes.USDCAssetIndex),
		QuoteAssetId:             int16(txtypes.USDCAssetIndex),
		StartTimestampMs:         tx.StartTimestampMs,
		EndTimestampMs:           tx.EndTimestampMs,
		SizeExtensionMultiplier:  int64(tx.SettlementCap) * quoteExtensionMultiplier,
		QuoteExtensionMultiplier: quoteExtensionMultiplier,
		SettlementCap:            tx.SettlementCap,
		SettlementType:           tx.SettlementType,
		DefaultPrice:             tx.DefaultPrice,
		TakerFee:                 tx.TakerFee,
		MakerFee:                 tx.MakerFee,
		MinBaseAmount:            tx.MinBaseAmount,
		MinQuoteAmount:           tx.MinQuoteAmount,
		OrderQuoteLimit:          tx.OrderQuoteLimit,
		OpenInterestLimit:        tx.OpenInterestLimit,
		IsFrozen:                 tx.IsFrozen,
		Symbol:                   symbol,
		SizeDecimals:             tx.SizeDecimals,
		PriceDecimals:            tx.PriceDecimals,
		ExpiredAt:                ops.ExpiredAt,
		Nonce:                    *ops.Nonce,
		L2TxAttributes:           ConstructL2TxAttributes(ops.TxAttributes),
	}
}

// binaryOptionsQuoteExtensionMultiplier returns 10^(12 - sizeDecimals - priceDecimals): quote amounts are
// scaled to USDC (6 decimals) times the collateral multiplier (6 decimals). Returns 0, which fails
// validation, when the decimals do not fit.
func binaryOptionsQuoteExtensionMultiplier(sizeDecimals, priceDecimals uint8) int64 {
	exp := 12 - int(sizeDecimals) - int(priceDecimals)
	if exp < 0 {
		return 0
	}
	multiplier := int64(1)
	for i := 0; i < exp; i++ {
		multiplier *= 10
	}
	return multiplier
}

func ConvertBinaryOptionsOperatorSettleMarketTx(tx *BinaryOptionsOperatorSettleMarketTxReq, ops *TransactOpts) *txtypes.BinaryOptionsOperatorSettleMarketTxInfo {
	return &txtypes.BinaryOptionsOperatorSettleMarketTxInfo{
		AccountIndex:    *ops.FromAccountIndex,
		ApiKeyIndex:     *ops.ApiKeyIndex,
		MarketSlot:      tx.MarketSlot,
		MarketIndex:     tx.MarketIndex,
		SettlementPrice: tx.SettlementPrice,
		IsRefund:        tx.IsRefund,
		ExpiredAt:       ops.ExpiredAt,
		Nonce:           *ops.Nonce,
		L2TxAttributes:  ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertBinaryOptionsOperatorUpdateMarketTx(tx *BinaryOptionsOperatorUpdateMarketTxReq, ops *TransactOpts) *txtypes.BinaryOptionsOperatorUpdateMarketTxInfo {
	return &txtypes.BinaryOptionsOperatorUpdateMarketTxInfo{
		AccountIndex:      *ops.FromAccountIndex,
		ApiKeyIndex:       *ops.ApiKeyIndex,
		MarketSlot:        tx.MarketSlot,
		MarketIndex:       tx.MarketIndex,
		StartTimestampMs:  tx.StartTimestampMs,
		EndTimestampMs:    tx.EndTimestampMs,
		TakerFee:          tx.TakerFee,
		MakerFee:          tx.MakerFee,
		LiquidationFee:    tx.LiquidationFee,
		MinBaseAmount:     tx.MinBaseAmount,
		MinQuoteAmount:    tx.MinQuoteAmount,
		OrderQuoteLimit:   tx.OrderQuoteLimit,
		OpenInterestLimit: tx.OpenInterestLimit,
		IsFrozen:          tx.IsFrozen,
		ExpiredAt:         ops.ExpiredAt,
		Nonce:             *ops.Nonce,
		L2TxAttributes:    ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertUpdateMarginTx(tx *UpdateMarginTxReq, ops *TransactOpts) *txtypes.L2UpdateMarginTxInfo {
	return &txtypes.L2UpdateMarginTxInfo{
		AccountIndex:   *ops.FromAccountIndex,
		ApiKeyIndex:    *ops.ApiKeyIndex,
		MarketIndex:    tx.MarketIndex,
		USDCAmount:     tx.USDCAmount,
		Direction:      tx.Direction,
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertSetMMPTx(tx *SetMMPTxReq, ops *TransactOpts) *txtypes.L2SetMMPTxInfo {
	return &txtypes.L2SetMMPTxInfo{
		AccountIndex:     *ops.FromAccountIndex,
		ApiKeyIndex:      *ops.ApiKeyIndex,
		SystemAssetIndex: tx.SystemAssetIndex,
		WindowMs:         tx.WindowMs,
		FrozenTimeMs:     tx.FrozenTimeMs,
		QtyLimit:         tx.QtyLimit,
		NetDeltaLimit:    tx.NetDeltaLimit,
		AbsDeltaLimit:    tx.AbsDeltaLimit,
		NetVegaLimit:     tx.NetVegaLimit,
		AbsVegaLimit:     tx.AbsVegaLimit,
		ExpiredAt:        ops.ExpiredAt,
		Nonce:            *ops.Nonce,
		L2TxAttributes:   ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertResetMMPTx(tx *ResetMMPTxReq, ops *TransactOpts) *txtypes.L2ResetMMPTxInfo {
	return &txtypes.L2ResetMMPTxInfo{
		AccountIndex:     *ops.FromAccountIndex,
		ApiKeyIndex:      *ops.ApiKeyIndex,
		SystemAssetIndex: tx.SystemAssetIndex,
		ExpiredAt:        ops.ExpiredAt,
		Nonce:            *ops.Nonce,
		L2TxAttributes:   ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertSetRFQTx(tx *SetRFQTxReq, ops *TransactOpts) (*txtypes.L2SetRFQTxInfo, error) {
	txInfo := &txtypes.L2SetRFQTxInfo{
		AccountIndex:          *ops.FromAccountIndex,
		ApiKeyIndex:           *ops.ApiKeyIndex,
		ExpiredAt:             ops.ExpiredAt,
		Nonce:                 *ops.Nonce,
		L2TxAttributes:        ConstructL2TxAttributes(ops.TxAttributes),
		RecipientAccountIndex: txtypes.NilAccountIndex,
	}
	for slot := range txtypes.RFQLegCount {
		txInfo.SetLegSlot(slot, txtypes.RFQLeg{MarketIndex: txtypes.NilMarketIndex})
	}
	if tx == nil {
		return txInfo, nil
	}
	if len(tx.OptionLegs) > txtypes.RFQMaxOptionLegs {
		return nil, fmt.Errorf("an RFQ can have at most %d options legs", txtypes.RFQMaxOptionLegs)
	}
	setLeg := func(slot int, leg *RFQLegReq) error {
		if leg == nil {
			return nil
		}
		if leg.Size <= 0 {
			return fmt.Errorf("an RFQ leg needs a positive size")
		}
		txInfo.SetLegSlot(slot, txtypes.RFQLeg{MarketIndex: leg.MarketIndex, Size: leg.Size, IsAsk: leg.IsAsk})
		return nil
	}
	if err := setLeg(txtypes.RFQPerpLegSlot, tx.PerpLeg); err != nil {
		return nil, err
	}
	if err := setLeg(txtypes.RFQSpotLegSlot, tx.SpotLeg); err != nil {
		return nil, err
	}
	for i := range tx.OptionLegs {
		if err := setLeg(txtypes.RFQFirstOptionLegSlot+i, &tx.OptionLegs[i]); err != nil {
			return nil, err
		}
	}
	if hasRFQLeg(txInfo) {
		txInfo.SystemAssetIndex = tx.SystemAssetIndex
		txInfo.RFQExpiredAt = tx.RFQExpiredAt
		if tx.RecipientAccountIndex != nil {
			txInfo.RecipientAccountIndex = *tx.RecipientAccountIndex
		}
	} else if tx.RecipientAccountIndex != nil {
		return nil, fmt.Errorf("a directed RFQ needs at least one leg")
	} else if tx.RFQExpiredAt != 0 {
		return nil, fmt.Errorf("an RFQ with an expiry needs at least one leg")
	}
	return txInfo, nil
}

func hasRFQLeg(txInfo *txtypes.L2SetRFQTxInfo) bool {
	for _, leg := range txInfo.LegSlots() {
		if leg.Size != 0 {
			return true
		}
	}
	return false
}

func ConvertSetRFQQuoteTx(tx *SetRFQQuoteTxReq, ops *TransactOpts) *txtypes.L2SetRFQQuoteTxInfo {
	txInfo := &txtypes.L2SetRFQQuoteTxInfo{
		AccountIndex:   *ops.FromAccountIndex,
		ApiKeyIndex:    *ops.ApiKeyIndex,
		RFQIndex:       tx.RFQIndex,
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}
	if tx.BidAmount != nil {
		txInfo.HasBid, txInfo.BidAmount, txInfo.BidExpiredAt = 1, *tx.BidAmount, tx.BidExpiredAt
	}
	if tx.AskAmount != nil {
		txInfo.HasAsk, txInfo.AskAmount, txInfo.AskExpiredAt = 1, *tx.AskAmount, tx.AskExpiredAt
	}
	return txInfo
}

func ConvertExecuteRFQTx(tx *ExecuteRFQTxReq, ops *TransactOpts) *txtypes.L2ExecuteRFQTxInfo {
	txInfo := &txtypes.L2ExecuteRFQTxInfo{
		AccountIndex:   *ops.FromAccountIndex,
		ApiKeyIndex:    *ops.ApiKeyIndex,
		RFQIndex:       tx.RFQIndex,
		IsAsk:          tx.IsAsk,
		ExpiredAt:      ops.ExpiredAt,
		Nonce:          *ops.Nonce,
		L2TxAttributes: ConstructL2TxAttributes(ops.TxAttributes),
	}
	if tx.LimitAmount != nil {
		txInfo.HasLimit, txInfo.LimitAmount = 1, *tx.LimitAmount
	}
	return txInfo
}

func ConvertUpdateAccountConfigTx(tx *UpdateAccountConfigTxReq, ops *TransactOpts) *txtypes.L2UpdateAccountConfigTxInfo {
	return &txtypes.L2UpdateAccountConfigTxInfo{
		AccountIndex:       *ops.FromAccountIndex,
		ApiKeyIndex:        *ops.ApiKeyIndex,
		AccountTradingMode: tx.AccountTradingMode,
		ExpiredAt:          ops.ExpiredAt,
		Nonce:              *ops.Nonce,
		L2TxAttributes:     ConstructL2TxAttributes(ops.TxAttributes),
	}
}

func ConvertUpdateAccountAssetConfigTx(tx *UpdateAccountAssetConfigTxReq, ops *TransactOpts) *txtypes.L2UpdateAccountAssetConfigTxInfo {
	return &txtypes.L2UpdateAccountAssetConfigTxInfo{
		AccountIndex:    *ops.FromAccountIndex,
		ApiKeyIndex:     *ops.ApiKeyIndex,
		AssetIndex:      tx.AssetIndex,
		AssetMarginMode: tx.AssetMarginMode,
		ExpiredAt:       ops.ExpiredAt,
		Nonce:           *ops.Nonce,
		L2TxAttributes:  ConstructL2TxAttributes(ops.TxAttributes),
	}
}
