//go:build js && wasm

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/elliottech/lighter-go/types"
	"github.com/elliottech/lighter-go/types/txtypes"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

func (c *LightClient) rfqTransactOpts(ops *TransactOpts) (*types.TransactOpts, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	res := &types.TransactOpts{
		FromAccountIndex: ops.FromAccountIndex,
		ApiKeyIndex:      ops.ApiKeyIndex,
		ExpiredAt:        ops.ExpiredAt,
		Nonce:            ops.Nonce,
		DryRun:           ops.DryRun,
	}
	var attrs types.L2TxAttributes
	if ops.SkipNonce {
		v := uint8(1)
		attrs.SkipNonce = &v
	}
	attrs.IntegratorAccountIndex = ops.IntegratorAccountIndex
	attrs.IntegratorTakerFee = ops.IntegratorTakerFee
	attrs.IntegratorMakerFee = ops.IntegratorMakerFee
	if !attrs.IsEmpty() {
		res.TxAttributes = &attrs
	}
	return res, nil
}

func (c *LightClient) GetSetRFQTransaction(tx *types.SetRFQTxReq, ops *TransactOpts) (*txtypes.L2SetRFQTxInfo, error) {
	tOps, err := c.rfqTransactOpts(ops)
	if err != nil {
		return nil, err
	}
	return types.ConstructSetRFQTx(c.keyManager, c.chainId, tx, tOps)
}

func (c *LightClient) GetSetRFQQuoteTransaction(tx *types.SetRFQQuoteTxReq, ops *TransactOpts) (*txtypes.L2SetRFQQuoteTxInfo, error) {
	tOps, err := c.rfqTransactOpts(ops)
	if err != nil {
		return nil, err
	}
	return types.ConstructSetRFQQuoteTx(c.keyManager, c.chainId, tx, tOps)
}

func (c *LightClient) GetExecuteRFQTransaction(tx *types.ExecuteRFQTxReq, ops *TransactOpts) (*txtypes.L2ExecuteRFQTxInfo, error) {
	tOps, err := c.rfqTransactOpts(ops)
	if err != nil {
		return nil, err
	}
	return types.ConstructExecuteRFQTx(c.keyManager, c.chainId, tx, tOps)
}

// parseSignedAmount reads a canonical base-10 int64: an optional '-', no leading zeros, no "-0".
func parseSignedAmount(value string) (int64, error) {
	digits := value
	if len(digits) > 0 && digits[0] == '-' {
		digits = digits[1:]
	}
	if len(digits) == 0 || len(digits) > 19 || (digits[0] == '0' && (len(digits) > 1 || len(value) > 1)) {
		return 0, fmt.Errorf("amount must be a canonical int64 string")
	}
	for _, digit := range digits {
		if digit < '0' || digit > '9' {
			return 0, fmt.Errorf("amount must be a canonical int64 string")
		}
	}
	amount, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("amount exceeds int64")
	}
	return amount, nil
}

func checkedWholeInt(v js.Value) int {
	if v.Type() == js.TypeNumber {
		f := v.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) || math.Trunc(f) != f {
			panic(argumentError("expected integer"))
		}
	}
	return checkedInt(v)
}

func isMissing(v js.Value) bool {
	return v.IsNull() || v.IsUndefined()
}

// optionalExpiredAt reads an RFQ or quote expiry: 0, null or undefined is the default, anything else unix
// milliseconds.
func optionalExpiredAt(v js.Value) int64 {
	if isMissing(v) || (v.Type() == js.TypeNumber && v.Float() == 0) {
		return 0
	}
	checkedWholeInt(v)
	return checkedExpiredAt(v)
}

func SetRFQL1SignBody(txInfo *txtypes.L2SetRFQTxInfo, lighterChainId uint32) (string, error) {
	if txInfo.RecipientAccountIndex == txtypes.NilAccountIndex {
		return "", nil
	}
	return txInfo.GetL1SignatureBody(lighterChainId)
}

func attachSetRFQL1Sig(accountIndex int64, txInfo string, l1Sig string) (*txtypes.L2SetRFQTxInfo, error) {
	tx := new(txtypes.L2SetRFQTxInfo)
	if err := json.Unmarshal([]byte(txInfo), tx); err != nil {
		return nil, fmt.Errorf("invalid SetRFQ txInfo: %w", err)
	}
	if tx.AccountIndex != accountIndex {
		return nil, fmt.Errorf("the RFQ is not the account %d's", accountIndex)
	}
	if err := tx.Validate(); err != nil {
		return nil, fmt.Errorf("invalid SetRFQ txInfo: %w", err)
	}
	if len(tx.Sig) == 0 {
		return nil, errors.New("the RFQ is not signed")
	}
	if tx.RecipientAccountIndex == txtypes.NilAccountIndex {
		return nil, errors.New("only a directed RFQ carries an L1 signature")
	}
	if tx.L1Sig != "" {
		return nil, errors.New("the RFQ already carries an L1 signature")
	}
	if !strings.HasPrefix(l1Sig, "0x") {
		l1Sig = "0x" + l1Sig
	}
	sig, err := hexutil.Decode(l1Sig)
	if err != nil || len(sig) != txtypes.L1SignatureLength {
		return nil, fmt.Errorf("the L1 signature must be %d bytes of hex", txtypes.L1SignatureLength)
	}
	tx.L1Sig = hexutil.Encode(sig)
	return tx, nil
}

func optionalSignedAmount(v js.Value, name string) (*int64, error) {
	if isMissing(v) {
		return nil, nil
	}
	amount, err := parseSignedAmount(checkedString(v))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &amount, nil
}

func rfqLeg(v js.Value) *types.RFQLegReq {
	if isMissing(v) {
		return nil
	}
	if v.Type() != js.TypeObject {
		panic(argumentError("expected RFQ leg object"))
	}
	return &types.RFQLegReq{
		MarketIndex: int64(checkedWholeInt(v.Get("marketIndex"))),
		Size:        int64(checkedWholeInt(v.Get("size"))),
		IsAsk:       checkedUint8(checkedWholeInt(v.Get("isAsk"))),
	}
}

func rfqTxOpts(args []js.Value, nonceIdx int) *TransactOpts {
	nonce := int64(checkedWholeInt(args[nonceIdx]))
	for i := nonceIdx + 1; i < len(args) && i <= nonceIdx+3; i++ {
		if !isMissing(args[i]) {
			checkedWholeInt(args[i])
		}
	}
	ops := new(TransactOpts)
	ops.Nonce = &nonce
	ops.IntegratorAccountIndex, ops.IntegratorTakerFee, ops.IntegratorMakerFee = integratorAttributes(args, nonceIdx+1)
	return ops
}

func rfqClient(args []js.Value) (*LightClient, error) {
	accountIndex := int64(checkedWholeInt(args[0]))
	if clients[accountIndex] == nil {
		return nil, fmt.Errorf("client is not created for the account index %d", accountIndex)
	}
	return clients[accountIndex], nil
}

// SignSetRFQ signs an L2SetRFQ transaction.
// Args: (accountIndex, systemAssetIndex, perpLeg, spotLeg, optionLegs, recipientAccountIndex, rfqExpiredAt, nonce,
// integratorAccountIndex?, integratorTakerFee?, integratorMakerFee?).
func SignSetRFQ(this js.Value, args []js.Value) any {
	client, err := rfqClient(args)
	if err != nil {
		return errPromise(err)
	}
	req := &types.SetRFQTxReq{
		SystemAssetIndex: checkedUint16(checkedWholeInt(args[1])),
		PerpLeg:          rfqLeg(args[2]),
		SpotLeg:          rfqLeg(args[3]),
	}
	if optionLegs := args[4]; !isMissing(optionLegs) {
		if !js.Global().Get("Array").Call("isArray", optionLegs).Bool() {
			panic(argumentError("expected optionLegs array"))
		}
		n := optionLegs.Length()
		if n > 64 {
			panic(argumentError("too many option legs"))
		}
		for i := 0; i < n; i++ {
			leg := rfqLeg(optionLegs.Index(i))
			if leg == nil {
				panic(argumentError("expected RFQ leg object"))
			}
			req.OptionLegs = append(req.OptionLegs, *leg)
		}
	}
	if recipient := args[5]; !isMissing(recipient) {
		recipientAccountIndex := int64(checkedWholeInt(recipient))
		req.RecipientAccountIndex = &recipientAccountIndex
	}
	req.RFQExpiredAt = optionalExpiredAt(args[6])
	ops := rfqTxOpts(args, 7)
	return promiseResult(func(resolve js.Value) {
		tx, err := client.GetSetRFQTransaction(req, ops)
		if err != nil {
			resolve.Invoke(errToJson(err))
			return
		}
		body, err := SetRFQL1SignBody(tx, client.ChainId())
		if err != nil {
			resolve.Invoke(errToJson(err))
			return
		}
		resp := getTxResponse(tx, client.ChainId())
		if _, failed := resp["error"]; !failed && body != "" {
			resp["messageToSign"] = body
		}
		resolve.Invoke(resp)
	})
}

// AttachSetRFQL1Sig adds the wallet's L1 signature over messageToSign to a directed SetRFQ.
// Args: (accountIndex, txInfo, l1Sig).
func AttachSetRFQL1Sig(this js.Value, args []js.Value) any {
	client, err := rfqClient(args)
	if err != nil {
		return errPromise(err)
	}
	accountIndex := int64(checkedWholeInt(args[0]))
	txInfo := checkedString(args[1])
	l1Sig := checkedString(args[2])
	return promiseResult(func(resolve js.Value) {
		tx, err := attachSetRFQL1Sig(accountIndex, txInfo, l1Sig)
		if err != nil {
			resolve.Invoke(errToJson(err))
			return
		}
		resolve.Invoke(getTxResponse(tx, client.ChainId()))
	})
}

// SignSetRFQQuote signs an L2SetRFQQuote transaction.
// Args: (accountIndex, rfqIndex, bidAmount, bidExpiredAt, askAmount, askExpiredAt, nonce,
// integratorAccountIndex?, integratorTakerFee?, integratorMakerFee?).
func SignSetRFQQuote(this js.Value, args []js.Value) any {
	client, err := rfqClient(args)
	if err != nil {
		return errPromise(err)
	}
	req := &types.SetRFQQuoteTxReq{
		RFQIndex:     int64(checkedWholeInt(args[1])),
		BidExpiredAt: optionalExpiredAt(args[3]),
		AskExpiredAt: optionalExpiredAt(args[5]),
	}
	if req.BidAmount, err = optionalSignedAmount(args[2], "bidAmount"); err != nil {
		return errPromise(err)
	}
	if req.AskAmount, err = optionalSignedAmount(args[4], "askAmount"); err != nil {
		return errPromise(err)
	}
	ops := rfqTxOpts(args, 6)
	return promiseResult(func(resolve js.Value) {
		tx, err := client.GetSetRFQQuoteTransaction(req, ops)
		if err != nil {
			resolve.Invoke(errToJson(err))
			return
		}
		resolve.Invoke(getTxResponse(tx, client.ChainId()))
	})
}

// SignExecuteRFQ signs an L2ExecuteRFQ transaction.
// Args: (accountIndex, rfqIndex, isAsk, limitAmount, nonce,
// integratorAccountIndex?, integratorTakerFee?, integratorMakerFee?).
func SignExecuteRFQ(this js.Value, args []js.Value) any {
	client, err := rfqClient(args)
	if err != nil {
		return errPromise(err)
	}
	req := &types.ExecuteRFQTxReq{
		RFQIndex: int64(checkedWholeInt(args[1])),
		IsAsk:    checkedUint8(checkedWholeInt(args[2])),
	}
	if req.LimitAmount, err = optionalSignedAmount(args[3], "limitAmount"); err != nil {
		return errPromise(err)
	}
	ops := rfqTxOpts(args, 4)
	return promiseResult(func(resolve js.Value) {
		tx, err := client.GetExecuteRFQTransaction(req, ops)
		if err != nil {
			resolve.Invoke(errToJson(err))
			return
		}
		resolve.Invoke(getTxResponse(tx, client.ChainId()))
	})
}
