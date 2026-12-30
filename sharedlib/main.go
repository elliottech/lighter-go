package main

import (
	"encoding/hex"
	"fmt"
	"time"
	"unsafe"

	"github.com/elliottech/lighter-go/client"
	"github.com/elliottech/lighter-go/client/http"
	"github.com/elliottech/lighter-go/signer"
	"github.com/elliottech/lighter-go/types"
	"github.com/elliottech/lighter-go/types/txtypes"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

/*
#include <stdlib.h>
#include <stdint.h>
typedef struct {
	char* str;
	char* err;
} StrOrErr;

typedef struct {
	uint8_t txType;
	char* txInfo;
	char* txHash;
	char* messageToSign;
	char* err;
} SignedTxResponse;

typedef struct {
	char* privateKey;
	char* publicKey;
	char* err;
} ApiKeyResponse;

typedef struct {
    int64_t MarketIndex;
    int64_t ClientOrderIndex;
    int64_t BaseAmount;
    uint32_t Price;
    uint8_t IsAsk;
    uint8_t Type;
    uint8_t TimeInForce;
    uint8_t ReduceOnly;
    uint32_t TriggerPrice;
    int64_t OrderExpiry;
} CreateOrderTxReq;

typedef struct {
    int16_t MarketSlot;
    int64_t StartTimestampMs;
    int64_t EndTimestampMs;
    uint32_t SettlementCap;
    uint8_t SettlementType;
    uint32_t DefaultPrice;
    uint32_t TakerFee;
    uint32_t MakerFee;
    int64_t MinBaseAmount;
    int64_t MinQuoteAmount;
    int64_t OrderQuoteLimit;
    int64_t OpenInterestLimit;
    uint8_t IsFrozen;
    char* Symbol;
    uint8_t SizeDecimals;
    uint8_t PriceDecimals;
} BinaryOptionsOperatorCreateMarketTxReq;

typedef struct {
    int16_t MarketSlot;
    int64_t MarketIndex;
    int64_t StartTimestampMs;
    int64_t EndTimestampMs;
    uint32_t TakerFee;
    uint32_t MakerFee;
    int64_t MinBaseAmount;
    int64_t MinQuoteAmount;
    int64_t OrderQuoteLimit;
    int64_t OpenInterestLimit;
    uint8_t IsFrozen;
} BinaryOptionsOperatorUpdateMarketTxReq;

typedef struct {
    int16_t MarketSlot;
    int64_t MarketIndex;
    uint32_t SettlementPrice;
    uint8_t IsRefund;
} BinaryOptionsOperatorSettleMarketTxReq;

typedef struct {
    uint16_t SystemAssetIndex;
    uint32_t WindowMs;
    uint32_t FrozenTimeMs;
    int64_t QtyLimit;
    int64_t NetDeltaLimit;
    int64_t AbsDeltaLimit;
    int64_t NetVegaLimit;
    int64_t AbsVegaLimit;
} SetMMPTxReq;

typedef struct {
    int64_t MarketIndex;
    int64_t Size;
    uint8_t IsAsk;
} RFQLegReq;

typedef struct {
    uint16_t SystemAssetIndex;
    uint8_t HasPerpLeg;
    RFQLegReq PerpLeg;
    uint8_t HasSpotLeg;
    RFQLegReq SpotLeg;
    uint8_t OptionLegCount;
    RFQLegReq OptionLegs[16];
    uint8_t HasRecipient;
    int64_t RecipientAccountIndex;
    int64_t RFQExpiredAt;
} SetRFQTxReq;

typedef struct {
    int64_t RFQIndex;
    uint8_t HasBid;
    int64_t BidAmount;
    int64_t BidExpiredAt;
    uint8_t HasAsk;
    int64_t AskAmount;
    int64_t AskExpiredAt;
} SetRFQQuoteTxReq;

typedef struct {
    int64_t RFQIndex;
    uint8_t IsAsk;
    uint8_t HasLimit;
    int64_t LimitAmount;
} ExecuteRFQTxReq;
*/
import "C"

var chainId uint32

func wrapErr(err any) *C.char {
	if err == nil {
		return nil
	}
	return C.CString(fmt.Sprintf("%v", err))
}

func messageToSign(txInfo txtypes.TxInfo) (string, error) {
	switch typed := txInfo.(type) {
	case *txtypes.L2ChangePubKeyTxInfo:
		return typed.GetL1SignatureBody(), nil
	case *txtypes.L2ChangeECDSAPubKeyTxInfo:
		return typed.GetL1SignatureBody(chainId), nil
	case *txtypes.L2TransferTxInfo:
		return typed.GetL1SignatureBody(chainId), nil
	case *txtypes.L2ApproveIntegratorTxInfo:
		return typed.GetL1SignatureBody(chainId), nil
	case *txtypes.L2SetRFQTxInfo:
		if typed.RecipientAccountIndex == txtypes.NilAccountIndex {
			return "", nil
		}
		return typed.GetL1SignatureBody(chainId)
	default:
		return "", nil
	}
}

func signedTxResponseErr(err any) C.SignedTxResponse {
	return C.SignedTxResponse{err: wrapErr(err)}
}

func signedTxResponsePanic(err any) C.SignedTxResponse {
	return signedTxResponseErr(fmt.Errorf("panic: %v", err))
}

func convertTxInfoToResponse(txInfo txtypes.TxInfo, err error) C.SignedTxResponse {
	if err != nil {
		return signedTxResponseErr(err)
	}
	if txInfo == nil {
		return signedTxResponseErr("nil transaction info")
	}

	txInfoStr, err := txInfo.GetTxInfo()
	if err != nil {
		return signedTxResponseErr(err)
	}

	msg, err := messageToSign(txInfo)
	if err != nil {
		return signedTxResponseErr(err)
	}

	resp := C.SignedTxResponse{
		txType: C.uint8_t(txInfo.GetTxType()),
		txInfo: C.CString(txInfoStr),
		txHash: C.CString(txInfo.GetTxHash()),
	}

	if msg != "" {
		resp.messageToSign = C.CString(msg)
	}

	return resp
}

// getClient returns the go TxClient from the specified cApiKeyIndex and cAccountIndex
func getClient(cApiKeyIndex C.int, cAccountIndex C.longlong) (*client.TxClient, error) {
	apiKeyIndex := uint8(cApiKeyIndex)
	accountIndex := int64(cAccountIndex)
	return client.GetClient(apiKeyIndex, accountIndex)
}

func CreateTxAttributesFromIsSkipNonce(skipNonce uint8) *types.L2TxAttributes {
	attr := types.L2TxAttributes{}
	if skipNonce == 1 {
		attr.SkipNonce = &skipNonce
	}
	return &attr
}

func CreateIntegratorTxAttributes(integratorAccountIndex int64, integratorTakerFee uint32, integratorMakerFee uint32, skipNonce uint8, selfTradeBehaviorMode uint8, selfTradeEqualityMode uint8, orderVersion int64, isMMP uint8) *types.L2TxAttributes {
	attr := types.L2TxAttributes{}
	if integratorAccountIndex != txtypes.NilIntegratorIndex {
		attr.IntegratorAccountIndex = &integratorAccountIndex
	}
	if integratorTakerFee != txtypes.NilIntegratorTakerFee {
		attr.IntegratorTakerFee = &integratorTakerFee
	}
	if integratorMakerFee != txtypes.NilIntegratorMakerFee {
		attr.IntegratorMakerFee = &integratorMakerFee
	}
	if skipNonce == 1 {
		attr.SkipNonce = &skipNonce
	}
	if selfTradeBehaviorMode != txtypes.SelfTradeBehaviorExpireMaker {
		attr.SelfTradeBehaviorMode = &selfTradeBehaviorMode
	}
	if selfTradeEqualityMode != txtypes.SelfTradeEqualityAccountIndex {
		attr.SelfTradeEqualityMode = &selfTradeEqualityMode
	}
	if orderVersion != txtypes.NilOrderVersion {
		attr.OrderVersion = &orderVersion
	}
	if isMMP != 0 {
		attr.IsMMP = &isMMP
	}
	return &attr
}

func CreateCancelAllTxAttributes(cancelAllMarketIndex int64, skipNonce uint8) *types.L2TxAttributes {
	attr := types.L2TxAttributes{}
	if cancelAllMarketIndex != txtypes.NilMarketIndex {
		attr.CancelAllMarketIndex = &cancelAllMarketIndex
	}
	if skipNonce == 1 {
		attr.SkipNonce = &skipNonce
	}
	return &attr
}

func getTransactOpts(cSkipNonce C.uint8_t, cNonce C.longlong) *types.TransactOpts {
	nonce := int64(cNonce)
	txAttributes := CreateTxAttributesFromIsSkipNonce(uint8(cSkipNonce))
	return &types.TransactOpts{
		Nonce:        &nonce,
		TxAttributes: txAttributes,
	}
}

func getIntegratorTransactOptsAll(cIntegratorAccountIndex C.longlong, cIntegratorTakerFee C.int, cIntegratorMakerFee C.int, cSkipNonce C.uint8_t, cNonce C.longlong, cSelfTradeBehaviorMode C.uint8_t, cSelfTradeEqualityMode C.uint8_t, cOrderVersion C.longlong, cIsMMP C.uint8_t) *types.TransactOpts {
	nonce := int64(cNonce)
	integratorAccountIndex := int64(cIntegratorAccountIndex)
	integratorTakerFee := uint32(cIntegratorTakerFee)
	integratorMakerFee := uint32(cIntegratorMakerFee)
	skipNonce := uint8(cSkipNonce)
	selfTradeBehaviorMode := uint8(cSelfTradeBehaviorMode)
	selfTradeEqualityMode := uint8(cSelfTradeEqualityMode)
	orderVersion := int64(cOrderVersion)
	isMMP := uint8(cIsMMP)
	txAttributes := CreateIntegratorTxAttributes(integratorAccountIndex, integratorTakerFee, integratorMakerFee, skipNonce, selfTradeBehaviorMode, selfTradeEqualityMode, orderVersion, isMMP)
	return &types.TransactOpts{
		Nonce:        &nonce,
		TxAttributes: txAttributes,
	}
}

func getCancelAllTransactOpts(cCancelAllMarketIndex C.longlong, cSkipNonce C.uint8_t, cNonce C.longlong) *types.TransactOpts {
	nonce := int64(cNonce)
	cancelAllMarketIndex := int64(cCancelAllMarketIndex)
	skipNonce := uint8(cSkipNonce)
	txAttributes := CreateCancelAllTxAttributes(cancelAllMarketIndex, skipNonce)
	return &types.TransactOpts{
		Nonce:        &nonce,
		TxAttributes: txAttributes,
	}
}

//export GenerateAPIKey
func GenerateAPIKey() (ret C.ApiKeyResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = C.ApiKeyResponse{err: wrapErr(fmt.Errorf("panic: %v", r))}
		}
	}()

	privateKeyStr, publicKeyStr, err := client.GenerateAPIKey()
	if err != nil {
		return C.ApiKeyResponse{err: wrapErr(err)}
	}

	return C.ApiKeyResponse{
		privateKey: C.CString(privateKeyStr),
		publicKey:  C.CString(publicKeyStr),
	}
}

//export GenerateSchnorrAPIKey
func GenerateSchnorrAPIKey() (ret C.ApiKeyResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = C.ApiKeyResponse{err: wrapErr(fmt.Errorf("panic: %v", r))}
		}
	}()

	privateKeyStr, publicKeyStr, err := client.GenerateSchnorrAPIKey()
	if err != nil {
		return C.ApiKeyResponse{err: wrapErr(err)}
	}

	return C.ApiKeyResponse{
		privateKey: C.CString(privateKeyStr),
		publicKey:  C.CString(publicKeyStr),
	}
}

//export CreateClient
func CreateClient(cUrl *C.char, cPrivateKey *C.char, cChainId C.int, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret *C.char) {
	defer func() {
		if r := recover(); r != nil {
			ret = wrapErr(fmt.Errorf("panic: %v", r))
		}
	}()

	url := C.GoString(cUrl)
	privateKey := C.GoString(cPrivateKey)
	chainId = uint32(cChainId)
	apiKeyIndex := uint8(cApiKeyIndex)
	accountIndex := int64(cAccountIndex)

	httpClient := http.NewClient(url)

	_, err := client.CreateClient(httpClient, privateKey, chainId, apiKeyIndex, accountIndex)
	return wrapErr(err)
}

//export CheckClient
func CheckClient(cApiKeyIndex C.int, cAccountIndex C.longlong) (ret *C.char) {
	defer func() {
		if r := recover(); r != nil {
			ret = wrapErr(fmt.Errorf("panic: %v", r))
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return wrapErr(err)
	}

	return wrapErr(c.Check())
}

//export SignChangePubKey
func SignChangePubKey(cPubKey *C.char, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	pubKeyStr := C.GoString(cPubKey)
	pubKeyBytes, err := hexutil.Decode(pubKeyStr)
	if err != nil {
		return signedTxResponseErr(err)
	}
	if len(pubKeyBytes) != 40 {
		return signedTxResponseErr(fmt.Errorf("invalid pub key length. expected 40 but got %v", len(pubKeyBytes)))
	}
	tx := types.ChangePubKeyReqFromBytes(pubKeyBytes)
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetChangePubKeyTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignChangeECDSAPubKey
func SignChangeECDSAPubKey(cPubKey *C.char, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	pubKeyStr := C.GoString(cPubKey)
	pubKeyBytes, err := hexutil.Decode(pubKeyStr)
	if err != nil {
		return signedTxResponseErr(err)
	}
	if len(pubKeyBytes) != signer.ECDSACompressedPubKeyLength {
		return signedTxResponseErr(fmt.Errorf("invalid pub key length. expected %v but got %v", signer.ECDSACompressedPubKeyLength, len(pubKeyBytes)))
	}
	tx := types.ChangeECDSAPubKeyReqFromBytes(pubKeyBytes)
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetChangeECDSAPubKeyTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignCreateOrder
func SignCreateOrder(cMarketIndex C.longlong, cClientOrderIndex C.longlong, cBaseAmount C.longlong, cPrice C.int, cIsAsk C.int, cOrderType C.int, cTimeInForce C.int, cReduceOnly C.int, cTriggerPrice C.int, cOrderExpiry C.longlong, cIntegratorAccountIndex C.longlong, cIntegratorTakerFee C.int, cIntegratorMakerFee C.int, cSelfTradeBehaviorMode C.uint8_t, cSelfTradeEqualityMode C.uint8_t, cIsMMP C.uint8_t, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	marketIndex := int64(cMarketIndex)
	clientOrderIndex := int64(cClientOrderIndex)
	baseAmount := int64(cBaseAmount)
	price := uint32(cPrice)
	isAsk := uint8(cIsAsk)
	orderType := uint8(cOrderType)
	timeInForce := uint8(cTimeInForce)
	reduceOnly := uint8(cReduceOnly)
	triggerPrice := uint32(cTriggerPrice)
	orderExpiry := int64(cOrderExpiry)

	if orderExpiry == -1 {
		orderExpiry = time.Now().Add(time.Hour * 24 * 28).UnixMilli() // 28 days
	}

	tx := &types.CreateOrderTxReq{
		MarketIndex:      marketIndex,
		ClientOrderIndex: clientOrderIndex,
		BaseAmount:       baseAmount,
		Price:            price,
		IsAsk:            isAsk,
		Type:             orderType,
		TimeInForce:      timeInForce,
		ReduceOnly:       reduceOnly,
		TriggerPrice:     triggerPrice,
		OrderExpiry:      orderExpiry,
	}
	ops := getIntegratorTransactOptsAll(cIntegratorAccountIndex, cIntegratorTakerFee, cIntegratorMakerFee, cSkipNonce, cNonce, cSelfTradeBehaviorMode, cSelfTradeEqualityMode, C.longlong(txtypes.NilOrderVersion), cIsMMP)

	txInfo, err := c.GetCreateOrderTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignCreateGroupedOrders
func SignCreateGroupedOrders(cGroupingType C.uint8_t, cOrders *C.CreateOrderTxReq, cLen C.int, cIntegratorAccountIndex C.longlong, cIntegratorTakerFee C.int, cIntegratorMakerFee C.int, cSelfTradeBehaviorMode C.uint8_t, cSelfTradeEqualityMode C.uint8_t, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	length := int(cLen)
	orders := make([]*types.CreateOrderTxReq, length)
	size := unsafe.Sizeof(*cOrders)
	for i := 0; i < length; i++ {
		order := (*C.CreateOrderTxReq)(unsafe.Pointer(uintptr(unsafe.Pointer(cOrders)) + uintptr(i)*uintptr(size)))

		orderExpiry := int64(order.OrderExpiry)
		if orderExpiry == -1 {
			orderExpiry = time.Now().Add(time.Hour * 24 * 28).UnixMilli()
		}

		orders[i] = &types.CreateOrderTxReq{
			MarketIndex:      int64(order.MarketIndex),
			ClientOrderIndex: int64(order.ClientOrderIndex),
			BaseAmount:       int64(order.BaseAmount),
			Price:            uint32(order.Price),
			IsAsk:            uint8(order.IsAsk),
			Type:             uint8(order.Type),
			TimeInForce:      uint8(order.TimeInForce),
			ReduceOnly:       uint8(order.ReduceOnly),
			TriggerPrice:     uint32(order.TriggerPrice),
			OrderExpiry:      orderExpiry,
		}
	}

	tx := &types.CreateGroupedOrdersTxReq{
		GroupingType: uint8(cGroupingType),
		Orders:       orders,
	}
	ops := getIntegratorTransactOptsAll(cIntegratorAccountIndex, cIntegratorTakerFee, cIntegratorMakerFee, cSkipNonce, cNonce, cSelfTradeBehaviorMode, cSelfTradeEqualityMode, C.longlong(txtypes.NilOrderVersion), 0)

	txInfo, err := c.GetCreateGroupedOrdersTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignCancelOrder
func SignCancelOrder(cMarketIndex C.longlong, cOrderIndex C.longlong, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	marketIndex := int64(cMarketIndex)
	orderIndex := int64(cOrderIndex)

	tx := &types.CancelOrderTxReq{
		MarketIndex: marketIndex,
		Index:       orderIndex,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetCancelOrderTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignWithdraw
func SignWithdraw(cAssetIndex C.int, cRouteType C.int, cAmount C.ulonglong, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	assetIndex := int16(cAssetIndex)
	routeType := uint8(cRouteType)
	amount := uint64(cAmount)

	tx := &types.WithdrawTxReq{
		AssetIndex: assetIndex,
		RouteType:  routeType,
		Amount:     amount,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetWithdrawTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignCreateSubAccount
func SignCreateSubAccount(cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetCreateSubAccountTransaction(ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignCancelAllOrders
func SignCancelAllOrders(cTimeInForce C.int, cTime C.longlong, cCancelAllMarketIndex C.longlong, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	timeInForce := uint8(cTimeInForce)
	t := int64(cTime)

	tx := &types.CancelAllOrdersTxReq{
		TimeInForce: timeInForce,
		Time:        t,
	}
	ops := getCancelAllTransactOpts(cCancelAllMarketIndex, cSkipNonce, cNonce)

	txInfo, err := c.GetCancelAllOrdersTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignModifyOrder
func SignModifyOrder(cMarketIndex C.longlong, cIndex C.longlong, cBaseAmount C.longlong, cPrice C.longlong, cTriggerPrice C.longlong, cIntegratorAccountIndex C.longlong, cIntegratorTakerFee C.int, cIntegratorMakerFee C.int, cSelfTradeBehaviorMode C.uint8_t, cSelfTradeEqualityMode C.uint8_t, cSkipNonce C.uint8_t, cNonce C.longlong, cOrderVersion C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	marketIndex := int64(cMarketIndex)
	index := int64(cIndex)
	baseAmount := int64(cBaseAmount)
	price := uint32(cPrice)
	triggerPrice := uint32(cTriggerPrice)

	tx := &types.ModifyOrderTxReq{
		MarketIndex:  marketIndex,
		Index:        index,
		BaseAmount:   baseAmount,
		Price:        price,
		TriggerPrice: triggerPrice,
	}
	ops := getIntegratorTransactOptsAll(cIntegratorAccountIndex, cIntegratorTakerFee, cIntegratorMakerFee, cSkipNonce, cNonce, cSelfTradeBehaviorMode, cSelfTradeEqualityMode, cOrderVersion, 0)
	orderVersion := int64(cOrderVersion)
	if orderVersion != txtypes.NilOrderVersion {
		ops.TxAttributes.OrderVersion = &orderVersion
	}

	txInfo, err := c.GetModifyOrderTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignTransfer
func SignTransfer(cToAccountIndex C.longlong, cAssetIndex C.int16_t, cFromRouteType, cToRouteType C.uint8_t, cAmount, cUsdcFee C.longlong, cMemo *C.char, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	toAccountIndex := int64(cToAccountIndex)
	assetIndex := int16(cAssetIndex)
	fromRouteType := uint8(cFromRouteType)
	toRouteType := uint8(cToRouteType)
	amount := int64(cAmount)
	usdcFee := int64(cUsdcFee)
	memo := [32]byte{}
	memoStr := C.GoString(cMemo)
	if len(memoStr) == 66 {
		if memoStr[0:2] == "0x" {
			memoStr = memoStr[2:66]
		} else {
			return signedTxResponseErr(fmt.Sprintf("memo expected to be 32 bytes or 64 hex encoded or 66 if 0x hex encoded -- long but received %v", len(memoStr)))
		}
	}

	// assume hex encoded here
	if len(memoStr) == 64 {
		b, err := hex.DecodeString(memoStr)
		if err != nil {
			return signedTxResponseErr(fmt.Sprintf("failed to decode hex string. err: %v", err))
		}

		for i := 0; i < 32; i += 1 {
			memo[i] = b[i]
		}
	} else if len(memoStr) == 32 {
		for i := 0; i < 32; i++ {
			memo[i] = byte(memoStr[i])
		}
	} else {
		return signedTxResponseErr(fmt.Sprintf("memo expected to be 32 bytes or 64 hex encoded or 66 if 0x hex encoded -- long but received %v", len(memoStr)))
	}

	tx := &types.TransferTxReq{
		ToAccountIndex: toAccountIndex,
		AssetIndex:     assetIndex,
		FromRouteType:  fromRouteType,
		ToRouteType:    toRouteType,
		Amount:         amount,
		USDCFee:        usdcFee,
		Memo:           memo,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetTransferTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignCreatePublicPool
func SignCreatePublicPool(cOperatorFee C.longlong, cInitialTotalShares C.int, cMinOperatorShareRate C.longlong, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	operatorFee := int64(cOperatorFee)
	initialTotalShares := int64(cInitialTotalShares)
	minOperatorShareRate := uint16(cMinOperatorShareRate)

	tx := &types.CreatePublicPoolTxReq{
		OperatorFee:          operatorFee,
		InitialTotalShares:   initialTotalShares,
		MinOperatorShareRate: minOperatorShareRate,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetCreatePublicPoolTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignUpdatePublicPool
func SignUpdatePublicPool(cPublicPoolIndex C.longlong, cStatus C.int, cOperatorFee C.longlong, cMinOperatorShareRate C.int, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	publicPoolIndex := int64(cPublicPoolIndex)
	status := uint8(cStatus)
	operatorFee := int64(cOperatorFee)
	minOperatorShareRate := uint16(cMinOperatorShareRate)

	tx := &types.UpdatePublicPoolTxReq{
		PublicPoolIndex:      publicPoolIndex,
		Status:               status,
		OperatorFee:          operatorFee,
		MinOperatorShareRate: minOperatorShareRate,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetUpdatePublicPoolTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignMintShares
func SignMintShares(cPublicPoolIndex C.longlong, cShareAmount C.longlong, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	publicPoolIndex := int64(cPublicPoolIndex)
	shareAmount := int64(cShareAmount)

	tx := &types.MintSharesTxReq{
		PublicPoolIndex: publicPoolIndex,
		ShareAmount:     shareAmount,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetMintSharesTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignBurnShares
func SignBurnShares(cPublicPoolIndex C.longlong, cShareAmount C.longlong, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	publicPoolIndex := int64(cPublicPoolIndex)
	shareAmount := int64(cShareAmount)

	tx := &types.BurnSharesTxReq{
		PublicPoolIndex: publicPoolIndex,
		ShareAmount:     shareAmount,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetBurnSharesTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignUpdateLeverage
func SignUpdateLeverage(cMarketIndex C.longlong, cInitialMarginFraction C.int, cMarginMode C.int, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	marketIndex := int64(cMarketIndex)
	initialMarginFraction := uint16(cInitialMarginFraction)
	marginMode := uint8(cMarginMode)

	tx := &types.UpdateLeverageTxReq{
		MarketIndex:           marketIndex,
		InitialMarginFraction: initialMarginFraction,
		MarginMode:            marginMode,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetUpdateLeverageTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export CreateAuthToken
func CreateAuthToken(cDeadline C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.StrOrErr) {
	defer func() {
		if r := recover(); r != nil {
			ret = C.StrOrErr{err: wrapErr(fmt.Errorf("panic: %v", r))}
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return C.StrOrErr{err: wrapErr(err)}
	}

	deadline := int64(cDeadline)
	if deadline == 0 {
		deadline = time.Now().Add(time.Hour * 7).Unix()
	}

	authToken, err := c.GetAuthToken(time.Unix(deadline, 0))
	if err != nil {
		return C.StrOrErr{err: wrapErr(err)}
	}

	return C.StrOrErr{str: C.CString(authToken)}
}

//export SignUpdateMargin
func SignUpdateMargin(cMarketIndex C.longlong, cUSDCAmount C.longlong, cDirection C.int, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	marketIndex := int64(cMarketIndex)
	usdcAmount := int64(cUSDCAmount)
	direction := uint8(cDirection)

	tx := &types.UpdateMarginTxReq{
		MarketIndex: marketIndex,
		USDCAmount:  usdcAmount,
		Direction:   direction,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetUpdateMarginTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignStakeAssets
func SignStakeAssets(cStakingPoolIndex C.longlong, cShareAmount C.longlong, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	stakingPoolIndex := int64(cStakingPoolIndex)
	shareAmount := int64(cShareAmount)

	tx := &types.StakeAssetsTxReq{
		StakingPoolIndex: stakingPoolIndex,
		ShareAmount:      shareAmount,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetStakeAssetsTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignUnstakeAssets
func SignUnstakeAssets(cStakingPoolIndex C.longlong, cShareAmount C.longlong, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	stakingPoolIndex := int64(cStakingPoolIndex)
	shareAmount := int64(cShareAmount)

	tx := &types.UnstakeAssetsTxReq{
		StakingPoolIndex: stakingPoolIndex,
		ShareAmount:      shareAmount,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetUnstakeAssetsTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignApproveIntegrator
func SignApproveIntegrator(cIntegratorIndex C.longlong, cMaxPerpsTakerFee C.uint32_t, cMaxPerpsMakerFee C.uint32_t, cMaxSpotTakerFee C.uint32_t, cMaxSpotMakerFee C.uint32_t, cApprovalExpiry C.longlong, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()
	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	IntegratorIndex := int64(cIntegratorIndex)
	MaxPerpsMakerFee := uint32(cMaxPerpsMakerFee)
	MaxPerpsTakerFee := uint32(cMaxPerpsTakerFee)
	MaxSpotMakerFee := uint32(cMaxSpotMakerFee)
	MaxSpotTakerFee := uint32(cMaxSpotTakerFee)
	ApprovalExpiry := int64(cApprovalExpiry)

	tx := &types.ApproveIntegratorTxReq{
		IntegratorAccountIndex: IntegratorIndex,
		MaxPerpsTakerFee:       MaxPerpsTakerFee,
		MaxPerpsMakerFee:       MaxPerpsMakerFee,
		MaxSpotTakerFee:        MaxSpotTakerFee,
		MaxSpotMakerFee:        MaxSpotMakerFee,
		ApprovalExpiry:         ApprovalExpiry,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)
	txInfo, err := c.GetApproveIntegratorTx(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignUpdateAccountConfig
func SignUpdateAccountConfig(cAccountTradingMode C.uint8_t, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	accountTradingMode := uint8(cAccountTradingMode)

	tx := &types.UpdateAccountConfigTxReq{
		AccountTradingMode: accountTradingMode,
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetUpdateAccountConfigTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignUpdateAccountAssetConfig
func SignUpdateAccountAssetConfig(cAssetIndex C.int16_t, cAssetMarginMode C.uint8_t, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	tx := &types.UpdateAccountAssetConfigTxReq{
		AssetIndex:      int16(cAssetIndex),
		AssetMarginMode: uint8(cAssetMarginMode),
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetUpdateAccountAssetConfigTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignBinaryOptionsOperatorCreateMarket
func SignBinaryOptionsOperatorCreateMarket(cReq *C.BinaryOptionsOperatorCreateMarketTxReq, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	tx := &types.BinaryOptionsOperatorCreateMarketTxReq{
		MarketSlot:        int16(cReq.MarketSlot),
		StartTimestampMs:  int64(cReq.StartTimestampMs),
		EndTimestampMs:    int64(cReq.EndTimestampMs),
		SettlementCap:     uint32(cReq.SettlementCap),
		SettlementType:    uint8(cReq.SettlementType),
		DefaultPrice:      uint32(cReq.DefaultPrice),
		TakerFee:          uint32(cReq.TakerFee),
		MakerFee:          uint32(cReq.MakerFee),
		MinBaseAmount:     int64(cReq.MinBaseAmount),
		MinQuoteAmount:    int64(cReq.MinQuoteAmount),
		OrderQuoteLimit:   int64(cReq.OrderQuoteLimit),
		OpenInterestLimit: int64(cReq.OpenInterestLimit),
		IsFrozen:          uint8(cReq.IsFrozen),
		Symbol:            C.GoString(cReq.Symbol),
		SizeDecimals:      uint8(cReq.SizeDecimals),
		PriceDecimals:     uint8(cReq.PriceDecimals),
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetBinaryOptionsOperatorCreateMarketTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignBinaryOptionsOperatorUpdateMarket
func SignBinaryOptionsOperatorUpdateMarket(cReq *C.BinaryOptionsOperatorUpdateMarketTxReq, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	tx := &types.BinaryOptionsOperatorUpdateMarketTxReq{
		MarketSlot:        int16(cReq.MarketSlot),
		MarketIndex:       int64(cReq.MarketIndex),
		StartTimestampMs:  int64(cReq.StartTimestampMs),
		EndTimestampMs:    int64(cReq.EndTimestampMs),
		TakerFee:          uint32(cReq.TakerFee),
		MakerFee:          uint32(cReq.MakerFee),
		MinBaseAmount:     int64(cReq.MinBaseAmount),
		MinQuoteAmount:    int64(cReq.MinQuoteAmount),
		OrderQuoteLimit:   int64(cReq.OrderQuoteLimit),
		OpenInterestLimit: int64(cReq.OpenInterestLimit),
		IsFrozen:          uint8(cReq.IsFrozen),
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetBinaryOptionsOperatorUpdateMarketTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignBinaryOptionsOperatorSettleMarket
func SignBinaryOptionsOperatorSettleMarket(cReq *C.BinaryOptionsOperatorSettleMarketTxReq, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	tx := &types.BinaryOptionsOperatorSettleMarketTxReq{
		MarketSlot:      int16(cReq.MarketSlot),
		MarketIndex:     int64(cReq.MarketIndex),
		SettlementPrice: uint32(cReq.SettlementPrice),
		IsRefund:        uint8(cReq.IsRefund),
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetBinaryOptionsOperatorSettleMarketTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignSetMMP
func SignSetMMP(cReq *C.SetMMPTxReq, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}
	if cReq == nil {
		return signedTxResponseErr("nil request")
	}

	tx := &types.SetMMPTxReq{
		SystemAssetIndex: uint16(cReq.SystemAssetIndex),
		WindowMs:         uint32(cReq.WindowMs),
		FrozenTimeMs:     uint32(cReq.FrozenTimeMs),
		QtyLimit:         int64(cReq.QtyLimit),
		NetDeltaLimit:    int64(cReq.NetDeltaLimit),
		AbsDeltaLimit:    int64(cReq.AbsDeltaLimit),
		NetVegaLimit:     int64(cReq.NetVegaLimit),
		AbsVegaLimit:     int64(cReq.AbsVegaLimit),
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetSetMMPTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignResetMMP
func SignResetMMP(cSystemAssetIndex C.uint16_t, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	tx := &types.ResetMMPTxReq{
		SystemAssetIndex: uint16(cSystemAssetIndex),
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetResetMMPTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignSetRFQ
func SignSetRFQ(cReq *C.SetRFQTxReq, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}

	var tx *types.SetRFQTxReq
	if cReq != nil {
		if int(cReq.OptionLegCount) > txtypes.RFQMaxOptionLegs {
			return signedTxResponseErr(fmt.Errorf("an RFQ can have at most %d options legs", txtypes.RFQMaxOptionLegs))
		}
		tx = &types.SetRFQTxReq{
			SystemAssetIndex: uint16(cReq.SystemAssetIndex),
			RFQExpiredAt:     int64(cReq.RFQExpiredAt),
		}
		if cReq.HasPerpLeg != 0 {
			tx.PerpLeg = &types.RFQLegReq{
				MarketIndex: int64(cReq.PerpLeg.MarketIndex),
				Size:        int64(cReq.PerpLeg.Size),
				IsAsk:       uint8(cReq.PerpLeg.IsAsk),
			}
		}
		if cReq.HasSpotLeg != 0 {
			tx.SpotLeg = &types.RFQLegReq{
				MarketIndex: int64(cReq.SpotLeg.MarketIndex),
				Size:        int64(cReq.SpotLeg.Size),
				IsAsk:       uint8(cReq.SpotLeg.IsAsk),
			}
		}
		if cReq.OptionLegCount > 0 {
			tx.OptionLegs = make([]types.RFQLegReq, int(cReq.OptionLegCount))
			for i := 0; i < int(cReq.OptionLegCount); i++ {
				tx.OptionLegs[i] = types.RFQLegReq{
					MarketIndex: int64(cReq.OptionLegs[i].MarketIndex),
					Size:        int64(cReq.OptionLegs[i].Size),
					IsAsk:       uint8(cReq.OptionLegs[i].IsAsk),
				}
			}
		}
		if cReq.HasRecipient != 0 {
			recipient := int64(cReq.RecipientAccountIndex)
			tx.RecipientAccountIndex = &recipient
		}
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetSetRFQTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignSetRFQQuote
func SignSetRFQQuote(cReq *C.SetRFQQuoteTxReq, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}
	if cReq == nil {
		return signedTxResponseErr("nil request")
	}

	tx := &types.SetRFQQuoteTxReq{
		RFQIndex:     int64(cReq.RFQIndex),
		BidExpiredAt: int64(cReq.BidExpiredAt),
		AskExpiredAt: int64(cReq.AskExpiredAt),
	}
	if cReq.HasBid != 0 {
		bid := int64(cReq.BidAmount)
		tx.BidAmount = &bid
	}
	if cReq.HasAsk != 0 {
		ask := int64(cReq.AskAmount)
		tx.AskAmount = &ask
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetSetRFQQuoteTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export SignExecuteRFQ
func SignExecuteRFQ(cReq *C.ExecuteRFQTxReq, cSkipNonce C.uint8_t, cNonce C.longlong, cApiKeyIndex C.int, cAccountIndex C.longlong) (ret C.SignedTxResponse) {
	defer func() {
		if r := recover(); r != nil {
			ret = signedTxResponsePanic(r)
		}
	}()

	c, err := getClient(cApiKeyIndex, cAccountIndex)
	if err != nil {
		return signedTxResponseErr(err)
	}
	if cReq == nil {
		return signedTxResponseErr("nil request")
	}

	tx := &types.ExecuteRFQTxReq{
		RFQIndex: int64(cReq.RFQIndex),
		IsAsk:    uint8(cReq.IsAsk),
	}
	if cReq.HasLimit != 0 {
		limit := int64(cReq.LimitAmount)
		tx.LimitAmount = &limit
	}
	ops := getTransactOpts(cSkipNonce, cNonce)

	txInfo, err := c.GetExecuteRFQTransaction(tx, ops)
	return convertTxInfoToResponse(txInfo, err)
}

//export Free
func Free(ptr unsafe.Pointer) {
	C.free(ptr)
}

func main() {}
