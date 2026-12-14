package txtypes

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/elliottech/lighter-go/signer"
)

type keccakVector struct {
	Name   string `json:"name"`
	TxType uint8  `json:"tx_type"`
	Fields []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"fields"`
	Attributes []struct {
		Type  uint8  `json:"type"`
		Value string `json:"value"`
	} `json:"attributes"`
	Lanes []string `json:"lanes"`
	Hash  string   `json:"tx_hash_keccak"`
}

// Field values of a vector, read as the Go type of the tx field they go to.
type vectorValues map[string]uint64

func (v vectorValues) i64(name string) int64   { return int64(v[name]) }
func (v vectorValues) i16(name string) int16   { return int16(v[name]) }
func (v vectorValues) u32(name string) uint32  { return uint32(v[name]) }
func (v vectorValues) u16(name string) uint16  { return uint16(v[name]) }
func (v vectorValues) u8(name string) uint8    { return uint8(v[name]) }
func (v vectorValues) limbs(name string) int64 { return int64(v[name+"_lo32"] | v[name+"_hi32"]<<32) }

func (v vectorValues) order(prefix string) *OrderInfo {
	return &OrderInfo{
		MarketIndex:      v.i64(prefix + "public_market_index"),
		ClientOrderIndex: v.i64(prefix + "client_order_index"),
		BaseAmount:       v.i64(prefix + "base_amount"),
		Price:            v.u32(prefix + "price"),
		IsAsk:            v.u8(prefix + "is_ask"),
		Type:             v.u8(prefix + "order_type"),
		TimeInForce:      v.u8(prefix + "time_in_force"),
		ReduceOnly:       v.u8(prefix + "reduce_only"),
		TriggerPrice:     v.u32(prefix + "trigger_price"),
		OrderExpiry:      v.i64(prefix + "order_expiry"),
	}
}

// The Go tx a vector describes, nil for a tx type this SDK does not sign.
func txInfoFromVector(txType uint8, v vectorValues, attr L2TxAttributes) TxInfo {
	account, apiKey, nonce, expiredAt := v.i64("account_index"), v.u8("api_key_index"), v.i64("nonce"), v.i64("expired_at")

	switch txType {
	case TxTypeL2ChangePubKey:
		tx := &L2ChangePubKeyTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr}
		for i := 0; i < 5; i++ {
			binary.LittleEndian.PutUint64(tx.PubKey[8*i:], v[fmt.Sprintf("pub_key_%d", i)])
		}
		return tx
	case TxTypeL2CreateSubAccount:
		return &L2CreateSubAccountTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr}
	case TxTypeL2CreatePublicPool:
		return &L2CreatePublicPoolTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			OperatorFee: v.i64("operator_fee"), InitialTotalShares: v.i64("initial_total_shares"), MinOperatorShareRate: v.u16("min_operator_share_rate")}
	case TxTypeL2UpdatePublicPool:
		return &L2UpdatePublicPoolTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			PublicPoolIndex: v.i64("public_pool_index"), Status: v.u8("status"), OperatorFee: v.i64("operator_fee"),
			MinOperatorShareRate: v.u16("min_operator_share_rate")}
	case TxTypeL2Transfer:
		return &L2TransferTxInfo{FromAccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			ToAccountIndex: v.i64("to_account_index"), AssetIndex: v.i16("asset_index"), FromRouteType: v.u8("from_route_type"),
			ToRouteType: v.u8("to_route_type"), Amount: v.limbs("amount"), USDCFee: v.limbs("usdc_fee"),
			Memo: [32]byte{1, 2, 3}} // not signed
	case TxTypeL2Withdraw:
		return &L2WithdrawTxInfo{FromAccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			AssetIndex: v.i16("asset_index"), RouteType: v.u8("route_type"), Amount: uint64(v.limbs("amount"))}
	case TxTypeL2CreateOrder:
		return &L2CreateOrderTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			OrderInfo: v.order("")}
	case TxTypeL2CancelOrder:
		return &L2CancelOrderTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			MarketIndex: v.i64("public_market_index"), Index: v.i64("index")}
	case TxTypeL2CancelAllOrders:
		return &L2CancelAllOrdersTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			TimeInForce: v.u8("time_in_force"), Time: v.i64("time")}
	case TxTypeL2ModifyOrder:
		return &L2ModifyOrderTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			MarketIndex: v.i64("public_market_index"), Index: v.i64("index"), BaseAmount: v.i64("base_amount"),
			Price: v.u32("price"), TriggerPrice: v.u32("trigger_price")}
	case TxTypeL2MintShares:
		return &L2MintSharesTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			PublicPoolIndex: v.i64("public_pool_index"), ShareAmount: v.i64("share_amount")}
	case TxTypeL2BurnShares:
		return &L2BurnSharesTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			PublicPoolIndex: v.i64("public_pool_index"), ShareAmount: v.i64("share_amount")}
	case TxTypeL2UpdateLeverage:
		return &L2UpdateLeverageTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			MarketIndex: v.i64("public_market_index"), InitialMarginFraction: v.u16("initial_margin_fraction"), MarginMode: v.u8("margin_mode")}
	case TxTypeL2CreateGroupedOrders:
		orders := make([]*OrderInfo, MaxGroupedOrderCount)
		for i := range orders {
			orders[i] = v.order(fmt.Sprintf("order%d_", i))
		}
		if *orders[2] == (OrderInfo{}) {
			orders = orders[:2] // an unused slot is all zero in the preimage
		}
		return &L2CreateGroupedOrdersTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			GroupingType: v.u8("grouping_type"), Orders: orders}
	case TxTypeL2UpdateMargin:
		return &L2UpdateMarginTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			MarketIndex: v.i64("public_market_index"), USDCAmount: v.limbs("usdc_amount"), Direction: v.u8("direction")}
	case TxTypeL2StakeAssets:
		return &L2StakeAssetsTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			StakingPoolIndex: v.i64("staking_pool_index"), ShareAmount: v.i64("share_amount")}
	case TxTypeL2UnstakeAssets:
		return &L2UnstakeAssetsTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			StakingPoolIndex: v.i64("staking_pool_index"), ShareAmount: v.i64("share_amount")}
	case TxTypeL2UpdateAccountConfig:
		return &L2UpdateAccountConfigTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			AccountTradingMode: v.u8("account_trading_mode")}
	case TxTypeL2UpdateAccountAssetConfig:
		return &L2UpdateAccountAssetConfigTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			AssetIndex: v.i16("asset_index"), AssetMarginMode: v.u8("asset_margin_mode")}
	case TxTypeL2ApproveIntegrator:
		return &L2ApproveIntegratorTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			IntegratorAccountIndex: v.i64("integrator_account_index"), MaxPerpsTakerFee: v.u32("max_perps_taker_fee"),
			MaxPerpsMakerFee: v.u32("max_perps_maker_fee"), MaxSpotTakerFee: v.u32("max_spot_taker_fee"),
			MaxSpotMakerFee: v.u32("max_spot_maker_fee"), ApprovalExpiry: v.i64("approval_expiry")}
	case TxTypeBinaryOptionsOperatorCreateMarket:
		return &BinaryOptionsOperatorCreateMarketTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			MarketSlot: v.i16("market_index"), MarketType: v.u8("market_type"), BaseAssetId: v.i16("base_asset_id"),
			QuoteAssetId: v.i16("quote_asset_id"), StartTimestampMs: v.i64("start_timestamp"), EndTimestampMs: v.i64("end_timestamp"),
			SizeExtensionMultiplier: v.i64("size_extension_multiplier"), QuoteExtensionMultiplier: v.i64("quote_extension_multiplier"),
			SettlementCap: v.u32("settlement_cap"), SettlementType: v.u8("settlement_type"), DefaultPrice: v.u32("default_price"),
			TakerFee: v.u32("taker_fee"), MakerFee: v.u32("maker_fee"), MinBaseAmount: v.i64("min_base_amount"),
			MinQuoteAmount: v.i64("min_quote_amount"), OrderQuoteLimit: v.i64("order_quote_limit"),
			OpenInterestLimit: v.i64("open_interest_limit"), IsFrozen: v.u8("is_frozen"),
			Symbol: [32]byte{1}, SizeDecimals: 2, PriceDecimals: 3} // not signed
	case TxTypeBinaryOptionsOperatorSettleMarket:
		return &BinaryOptionsOperatorSettleMarketTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			MarketSlot: v.i16("market_index"), MarketIndex: v.i64("public_market_index"),
			SettlementPrice: v.u32("settlement_price"), IsRefund: v.u8("is_refund")}
	case TxTypeBinaryOptionsOperatorUpdateMarket:
		return &BinaryOptionsOperatorUpdateMarketTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			MarketSlot: v.i16("market_index"), MarketIndex: v.i64("public_market_index"),
			StartTimestampMs: v.i64("start_timestamp"), EndTimestampMs: v.i64("end_timestamp"), TakerFee: v.u32("taker_fee"),
			MakerFee: v.u32("maker_fee"), LiquidationFee: v.u32("liquidation_fee"), MinBaseAmount: v.i64("min_base_amount"),
			MinQuoteAmount: v.i64("min_quote_amount"), OrderQuoteLimit: v.i64("order_quote_limit"),
			OpenInterestLimit: v.i64("open_interest_limit"), IsFrozen: v.u8("is_frozen")}
	case TxTypeL2ChangeECDSAPubKey:
		tx := &L2ChangeECDSAPubKeyTxInfo{AccountIndex: account, ApiKeyIndex: apiKey, Nonce: nonce, ExpiredAt: expiredAt, L2TxAttributes: attr,
			KeyType: v.u8("key_type")}
		tx.PubKey[0] = 0x02 + v.u8("pub_key_y_odd")
		for i := 0; i < 8; i++ {
			binary.BigEndian.PutUint32(tx.PubKey[1+4*(7-i):], v.u32(fmt.Sprintf("pub_key_x_%d", i)))
		}
		return tx
	}
	return nil
}

// Tx types of the vectors this SDK has no tx for (sent by the backend's own clients only).
var unsignedByThisSDK = map[uint8]string{
	33: "create_staking_pool",
	43: "strategy_transfer",
	44: "update_market_config",
	48: "update_asset_config",
	53: "update_market_slot",
}

// Every vector of the contract (docs/keccak-tx-hash/vectors.json of the circuits repo), hashed from
// the tx struct this SDK signs.
func TestKeccakHashVectors(t *testing.T) {
	raw, err := os.ReadFile("../keccaktx/testdata/vectors.json")
	require.NoError(t, err)
	var file struct {
		Vectors []keccakVector `json:"vectors"`
	}
	require.NoError(t, json.Unmarshal(raw, &file))
	require.NotEmpty(t, file.Vectors)

	covered := 0
	for _, vec := range file.Vectors {
		values := vectorValues{}
		for _, f := range vec.Fields {
			value, err := strconv.ParseUint(f.Value, 10, 64)
			require.NoError(t, err, vec.Name)
			values[f.Name] = value
		}
		attr := L2TxAttributes{}
		for _, a := range vec.Attributes {
			value, err := strconv.ParseInt(a.Value, 10, 64)
			require.NoError(t, err, vec.Name)
			attr[a.Type] = value
		}

		txInfo := txInfoFromVector(vec.TxType, values, attr)
		if txInfo == nil {
			_, known := unsignedByThisSDK[vec.TxType]
			require.True(t, known, "no tx for vector", vec.Name)
			continue
		}
		require.Equal(t, vec.TxType, txInfo.GetTxType(), vec.Name)
		if vec.TxType == TxTypeL2ChangeECDSAPubKey && values["key_type"] != uint64(signer.KeyTypeECDSAKeccak) {
			// only a tx installing an ECDSA-Keccak key is signed over the Keccak tx hash
			continue
		}

		chainId := uint32(values["chain_id"])
		lanes, err := KeccakPreimage(txInfo, chainId)
		require.NoError(t, err, vec.Name)
		for i, want := range vec.Lanes {
			require.Equal(t, want, strconv.FormatUint(lanes[i], 10), vec.Name, "lane", i)
		}
		hash, err := KeccakSigningHash(txInfo, chainId)
		require.NoError(t, err, vec.Name)
		require.Equal(t, vec.Hash, hex.EncodeToString(hash), vec.Name)
		covered++
	}
	require.Greater(t, covered, 40)
}

func TestSigningHashSelectsHashByKeyType(t *testing.T) {
	txInfo := &L2CreateSubAccountTxInfo{AccountIndex: 7, ApiKeyIndex: 3, Nonce: 5, ExpiredAt: 1_700_000_000_000}
	poseidonHash, err := txInfo.Hash(304)
	require.NoError(t, err)
	keccakHash, err := KeccakSigningHash(txInfo, 304)
	require.NoError(t, err)
	require.Len(t, keccakHash, signer.KeccakSigningHashLength)
	require.Len(t, poseidonHash, HashLength)

	for keyType, want := range map[uint8][]byte{
		signer.KeyTypeSchnorr:     poseidonHash,
		signer.KeyTypeECDSA:       poseidonHash,
		signer.KeyTypeECDSAKeccak: keccakHash,
	} {
		hash, err := SigningHash(txInfo, 304, keyType)
		require.NoError(t, err)
		require.Equal(t, want, hash, keyType)
	}

	otherChain, err := KeccakSigningHash(txInfo, 300)
	require.NoError(t, err)
	require.True(t, hex.EncodeToString(otherChain) != hex.EncodeToString(keccakHash))
}

func TestChangeECDSAPubKeyL1SignatureBodyNamesKeccakKeyType(t *testing.T) {
	txInfo := &L2ChangeECDSAPubKeyTxInfo{AccountIndex: 40, ApiKeyIndex: 3, Nonce: 7, ExpiredAt: 1_765_432_100_000}
	txInfo.PubKey[0] = 2
	body := "Register Lighter Account\n\npubkey: 0x02" + strings.Repeat("0", 64) + "\nnonce: 0x0000000000000007" +
		"\naccount index: 0x0000000000000028\napi key index: 0x0000000000000003\nexpired at: 0x0000019b0bf404a0\nchainId: 0x0000000000000130"

	require.Equal(t, body, txInfo.GetL1SignatureBody(304))
	txInfo.KeyType = signer.KeyTypeECDSA
	require.Equal(t, body, txInfo.GetL1SignatureBody(304))
	txInfo.KeyType = signer.KeyTypeECDSAKeccak
	require.Equal(t, body+"\nkey type: 0x0000000000000002", txInfo.GetL1SignatureBody(304))
}

// The widths of layout version 2: what the sequencer accepts fits, what does not fit is rejected.
func TestKeccakSigningHashFieldWidths(t *testing.T) {
	cancel := func() *L2CancelOrderTxInfo {
		return &L2CancelOrderTxInfo{AccountIndex: 7, ApiKeyIndex: 3, MarketIndex: 1, Index: 5, Nonce: 5, ExpiredAt: 1_700_000_000_000}
	}
	txInfo := cancel()
	base, err := KeccakSigningHash(txInfo, 304)
	require.NoError(t, err)

	// every order index the sequencer accepts (up to 2^60 - 1) fits its two 4-byte pieces
	txInfo.Index = 1<<60 - 1
	maxIndex, err := KeccakSigningHash(txInfo, 304)
	require.NoError(t, err)
	require.True(t, hex.EncodeToString(base) != hex.EncodeToString(maxIndex))
	// and the high piece is signed
	txInfo.Index = 1<<60 - 1 - 1<<32
	highPiece, err := KeccakSigningHash(txInfo, 304)
	require.NoError(t, err)
	require.True(t, hex.EncodeToString(highPiece) != hex.EncodeToString(maxIndex))

	txInfo = cancel()
	txInfo.Nonce = 1<<48 - 1
	_, err = KeccakSigningHash(txInfo, 304)
	require.NoError(t, err)
	txInfo.Nonce = 1 << 48
	_, err = KeccakSigningHash(txInfo, 304)
	require.Error(t, err)

	txInfo = cancel()
	txInfo.ExpiredAt = 1 << 48
	_, err = KeccakSigningHash(txInfo, 304)
	require.Error(t, err)

	txInfo = cancel()
	txInfo.Nonce = -1
	_, err = KeccakSigningHash(txInfo, 304)
	require.Error(t, err)
}
