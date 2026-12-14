package txtypes

import (
	"encoding/binary"
	"fmt"

	"github.com/elliottech/lighter-go/signer"
	"github.com/elliottech/lighter-go/types/keccaktx"
)

// The Keccak tx hash, signed by ECDSA-Keccak api keys (signer.KeyTypeECDSAKeccak) instead of the
// Poseidon2 tx hash. The field layouts live in types/keccaktx (layouts.json); this file only names
// the value of each field of each tx type.

// keccakOrderFields are the field names of one order, as in the layouts.
var keccakOrderFields = [...]string{
	"public_market_index", "client_order_index", "base_amount", "price", "is_ask",
	"order_type", "time_in_force", "reduce_only", "trigger_price", "order_expiry",
}

type keccakValues map[string]uint64

func (kv keccakValues) u(name string, value uint64) {
	kv[name] = value
}

// Signed Go fields are written as the Poseidon2 hash absorbs them, by their bit pattern;
// Validate() rejects negative values and the layout rejects values wider than the field.
func (kv keccakValues) i(name string, value int64) {
	kv[name] = uint64(value)
}

func (kv keccakValues) header(accountIndex int64, apiKeyIndex uint8, nonce int64, expiredAt int64) {
	kv.i("account_index", accountIndex)
	kv.u("api_key_index", uint64(apiKeyIndex))
	kv.i("nonce", nonce)
	kv.i("expired_at", expiredAt)
}

// A 64-bit amount is written as two 4-byte fields, low limb first.
func (kv keccakValues) limbs(name string, value uint64) {
	kv[name+"_lo32"] = value & 0xFFFFFFFF
	kv[name+"_hi32"] = value >> 32
}

func (kv keccakValues) order(prefix string, o *OrderInfo) {
	values := [...]uint64{
		uint64(o.MarketIndex), uint64(o.ClientOrderIndex), uint64(o.BaseAmount), uint64(o.Price), uint64(o.IsAsk),
		uint64(o.Type), uint64(o.TimeInForce), uint64(o.ReduceOnly), uint64(o.TriggerPrice), uint64(o.OrderExpiry),
	}
	for i, name := range keccakOrderFields {
		kv[prefix+name] = values[i]
	}
}

// keccakFieldValues returns the value of every layout field of the tx, by name, and its attributes.
func keccakFieldValues(txInfo TxInfo, chainId uint32) (map[string]uint64, L2TxAttributes, error) {
	kv := make(keccakValues, 16)
	var attr L2TxAttributes

	kv.u("chain_id", uint64(chainId))
	kv.u("tx_type", uint64(txInfo.GetTxType()))

	switch tx := txInfo.(type) {
	case *L2ChangePubKeyTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		for i := 0; i < 5; i++ {
			kv.u(fmt.Sprintf("pub_key_%d", i), binary.LittleEndian.Uint64(tx.PubKey[8*i:]))
		}
	case *L2CreateSubAccountTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
	case *L2CreatePublicPoolTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("operator_fee", tx.OperatorFee)
		kv.i("initial_total_shares", tx.InitialTotalShares)
		kv.u("min_operator_share_rate", uint64(tx.MinOperatorShareRate))
	case *L2UpdatePublicPoolTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("public_pool_index", tx.PublicPoolIndex)
		kv.u("status", uint64(tx.Status))
		kv.i("operator_fee", tx.OperatorFee)
		kv.u("min_operator_share_rate", uint64(tx.MinOperatorShareRate))
	case *L2TransferTxInfo:
		kv.header(tx.FromAccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("to_account_index", tx.ToAccountIndex)
		kv.u("asset_index", uint64(uint16(tx.AssetIndex)))
		kv.u("from_route_type", uint64(tx.FromRouteType))
		kv.u("to_route_type", uint64(tx.ToRouteType))
		kv.limbs("amount", uint64(tx.Amount))
		kv.limbs("usdc_fee", uint64(tx.USDCFee))
	case *L2WithdrawTxInfo:
		kv.header(tx.FromAccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.u("asset_index", uint64(uint16(tx.AssetIndex)))
		kv.u("route_type", uint64(tx.RouteType))
		kv.limbs("amount", tx.Amount)
	case *L2CreateOrderTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		if tx.OrderInfo == nil {
			return nil, nil, fmt.Errorf("keccak tx hash: missing order info")
		}
		kv.order("", tx.OrderInfo)
	case *L2CancelOrderTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("public_market_index", tx.MarketIndex)
		kv.i("index", tx.Index)
	case *L2CancelAllOrdersTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.u("time_in_force", uint64(tx.TimeInForce))
		kv.i("time", tx.Time)
	case *L2ModifyOrderTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("public_market_index", tx.MarketIndex)
		kv.i("index", tx.Index)
		kv.i("base_amount", tx.BaseAmount)
		kv.u("price", uint64(tx.Price))
		kv.u("trigger_price", uint64(tx.TriggerPrice))
	case *L2MintSharesTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("public_pool_index", tx.PublicPoolIndex)
		kv.i("share_amount", tx.ShareAmount)
	case *L2BurnSharesTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("public_pool_index", tx.PublicPoolIndex)
		kv.i("share_amount", tx.ShareAmount)
	case *L2UpdateLeverageTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("public_market_index", tx.MarketIndex)
		kv.u("initial_margin_fraction", uint64(tx.InitialMarginFraction))
		kv.u("margin_mode", uint64(tx.MarginMode))
	case *L2CreateGroupedOrdersTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		if len(tx.Orders) == 0 || len(tx.Orders) > int(MaxGroupedOrderCount) {
			return nil, nil, fmt.Errorf("keccak tx hash: invalid grouped order count %d", len(tx.Orders))
		}
		kv.u("grouping_type", uint64(tx.GroupingType))
		// All order slots are written; an unused slot is all zero.
		for i := 0; i < int(MaxGroupedOrderCount); i++ {
			order := &OrderInfo{}
			if i < len(tx.Orders) && tx.Orders[i] != nil {
				order = tx.Orders[i]
			}
			kv.order(fmt.Sprintf("order%d_", i), order)
		}
	case *L2UpdateMarginTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("public_market_index", tx.MarketIndex)
		kv.limbs("usdc_amount", uint64(tx.USDCAmount))
		kv.u("direction", uint64(tx.Direction))
	case *L2StakeAssetsTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("staking_pool_index", tx.StakingPoolIndex)
		kv.i("share_amount", tx.ShareAmount)
	case *L2UnstakeAssetsTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("staking_pool_index", tx.StakingPoolIndex)
		kv.i("share_amount", tx.ShareAmount)
	case *L2UpdateAccountConfigTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.u("account_trading_mode", uint64(tx.AccountTradingMode))
	case *L2UpdateAccountAssetConfigTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.u("asset_index", uint64(uint16(tx.AssetIndex)))
		kv.u("asset_margin_mode", uint64(tx.AssetMarginMode))
	case *L2ApproveIntegratorTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.i("integrator_account_index", tx.IntegratorAccountIndex)
		kv.u("max_perps_taker_fee", uint64(tx.MaxPerpsTakerFee))
		kv.u("max_perps_maker_fee", uint64(tx.MaxPerpsMakerFee))
		kv.u("max_spot_taker_fee", uint64(tx.MaxSpotTakerFee))
		kv.u("max_spot_maker_fee", uint64(tx.MaxSpotMakerFee))
		kv.i("approval_expiry", tx.ApprovalExpiry)
	case *BinaryOptionsOperatorCreateMarketTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.u("market_index", uint64(uint16(tx.MarketSlot)))
		kv.u("market_type", uint64(tx.MarketType))
		kv.u("base_asset_id", uint64(uint16(tx.BaseAssetId)))
		kv.u("quote_asset_id", uint64(uint16(tx.QuoteAssetId)))
		kv.i("start_timestamp", tx.StartTimestampMs)
		kv.i("end_timestamp", tx.EndTimestampMs)
		kv.i("size_extension_multiplier", tx.SizeExtensionMultiplier)
		kv.i("quote_extension_multiplier", tx.QuoteExtensionMultiplier)
		kv.u("settlement_cap", uint64(tx.SettlementCap))
		kv.u("settlement_type", uint64(tx.SettlementType))
		kv.u("default_price", uint64(tx.DefaultPrice))
		kv.u("taker_fee", uint64(tx.TakerFee))
		kv.u("maker_fee", uint64(tx.MakerFee))
		kv.i("min_base_amount", tx.MinBaseAmount)
		kv.i("min_quote_amount", tx.MinQuoteAmount)
		kv.i("order_quote_limit", tx.OrderQuoteLimit)
		kv.i("open_interest_limit", tx.OpenInterestLimit)
		kv.u("is_frozen", uint64(tx.IsFrozen))
	case *BinaryOptionsOperatorSettleMarketTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.u("market_index", uint64(uint16(tx.MarketSlot)))
		kv.i("public_market_index", tx.MarketIndex)
		kv.u("settlement_price", uint64(tx.SettlementPrice))
		kv.u("is_refund", uint64(tx.IsRefund))
	case *BinaryOptionsOperatorUpdateMarketTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		kv.u("market_index", uint64(uint16(tx.MarketSlot)))
		kv.i("public_market_index", tx.MarketIndex)
		kv.i("start_timestamp", tx.StartTimestampMs)
		kv.i("end_timestamp", tx.EndTimestampMs)
		kv.u("taker_fee", uint64(tx.TakerFee))
		kv.u("maker_fee", uint64(tx.MakerFee))
		kv.u("liquidation_fee", uint64(tx.LiquidationFee))
		kv.i("min_base_amount", tx.MinBaseAmount)
		kv.i("min_quote_amount", tx.MinQuoteAmount)
		kv.i("order_quote_limit", tx.OrderQuoteLimit)
		kv.i("open_interest_limit", tx.OpenInterestLimit)
		kv.u("is_frozen", uint64(tx.IsFrozen))
	case *L2ChangeECDSAPubKeyTxInfo:
		kv.header(tx.AccountIndex, tx.ApiKeyIndex, tx.Nonce, tx.ExpiredAt)
		attr = tx.L2TxAttributes
		// The compressed key as the api key leaf holds it: x as 8 little-endian u32 limbs, y parity.
		if tx.PubKey[0] != 0x02 && tx.PubKey[0] != 0x03 {
			return nil, nil, ErrPubKeyInvalid
		}
		for i := 0; i < 8; i++ {
			kv.u(fmt.Sprintf("pub_key_x_%d", i), uint64(binary.BigEndian.Uint32(tx.PubKey[1+4*(7-i):])))
		}
		kv.u("pub_key_y_odd", uint64(tx.PubKey[0]-0x02))
		kv.u("key_type", uint64(tx.InstalledKeyType()))
	default:
		return nil, nil, fmt.Errorf("keccak tx hash: unsupported tx type %d", txInfo.GetTxType())
	}

	return kv, attr, nil
}

// KeccakPreimage returns the 33 lanes of the Keccak tx hash preimage of an L2 tx.
func KeccakPreimage(txInfo TxInfo, lighterChainId uint32) (lanes [keccaktx.Words]uint64, err error) {
	values, attr, err := keccakFieldValues(txInfo, lighterChainId)
	if err != nil {
		return lanes, err
	}

	attributes := make([]keccaktx.Attribute, 0, NbAttributesPerTx)
	if !attr.IsEmpty() {
		for _, attrType := range attr.getNormalizedTypes() {
			if attrType == 0 {
				continue
			}
			attributes = append(attributes, keccaktx.Attribute{Type: attrType, Value: uint64(attr[attrType])})
		}
	}

	return keccaktx.Lanes(txInfo.GetTxType(), values, attributes)
}

// KeccakHash returns the Keccak tx hash zero padded to HashLength, the size every tx hash is
// carried in. The first keccaktx.HashBytes bytes are the digest an ECDSA-Keccak key signs.
func KeccakHash(txInfo TxInfo, lighterChainId uint32) ([]byte, error) {
	lanes, err := KeccakPreimage(txInfo, lighterChainId)
	if err != nil {
		return nil, err
	}
	digest := keccaktx.Hash(lanes)
	hash := make([]byte, HashLength)
	copy(hash, digest[:])
	return hash, nil
}

// SignedHash returns the tx hash a key of `signerKeyType` signs: the Keccak tx hash for an
// ECDSA-Keccak key, the Poseidon2 tx hash for every other key. Always HashLength bytes.
func SignedHash(txInfo TxInfo, lighterChainId uint32, signerKeyType uint8) ([]byte, error) {
	if signerKeyType == signer.KeyTypeECDSAKeccak {
		return KeccakHash(txInfo, lighterChainId)
	}
	return txInfo.Hash(lighterChainId)
}
