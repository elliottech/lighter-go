package client

import (
	"testing"

	"github.com/elliottech/lighter-go/types"
	"github.com/elliottech/lighter-go/types/txtypes"
)

const (
	testChainID      uint32 = 304
	testAccountIndex int64  = 1
	testAPIKeyIndex  uint8  = 0
	testNonce        int64  = 42
)

func newTestClient(t *testing.T, privateKey string) *TxClient {
	t.Helper()
	c, err := NewTxClient(nil, privateKey, testAccountIndex, testAPIKeyIndex, testChainID)
	if err != nil {
		t.Fatalf("NewTxClient failed: %v", err)
	}
	return c
}

func opsWithSkipNonce(skipNonce uint8, nonce int64) *types.TransactOpts {
	attr := &types.L2TxAttributes{}
	if skipNonce == 1 {
		sn := skipNonce
		attr.SkipNonce = &sn
	}
	n := nonce
	return &types.TransactOpts{
		Nonce:        &n,
		TxAttributes: attr,
	}
}

func assertSkipNonce(t *testing.T, name string, attrs txtypes.L2TxAttributes, expectedSet bool) {
	t.Helper()
	if expectedSet {
		if attrs == nil {
			t.Errorf("%s: attributes map should be non-nil when skipNonce=1", name)
			return
		}
		att, ok := attrs[txtypes.AttributeTypeSkipTxNonce]
		if !ok {
			t.Errorf("%s: SkipTxNonce key missing", name)
			return
		}
		if att != 1 {
			t.Errorf("%s: SkipTxNonce = %d, want 1", name, att)
		}
		return
	}
	if attrs != nil {
		t.Errorf("%s: attributes map should be nil when skipNonce=0, got %v", name, attrs)
	}
}

func TestGenerateAPIKey(t *testing.T) {
	priv, pub, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("GenerateAPIKey error: %v", err)
	}
	if len(priv) < 3 || priv[:2] != "0x" {
		t.Errorf("privateKey should be a 0x-prefixed hex string, got %q", priv)
	}
	if len(pub) < 3 || pub[:2] != "0x" {
		t.Errorf("publicKey should be a 0x-prefixed hex string, got %q", pub)
	}
}

func TestCreateClient(t *testing.T) {
	priv, _, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("GenerateAPIKey error: %v", err)
	}
	c := newTestClient(t, priv)
	if c.GetChainId() != testChainID {
		t.Errorf("chainId = %d, want %d", c.GetChainId(), testChainID)
	}
	if c.GetAccountIndex() != testAccountIndex {
		t.Errorf("accountIndex = %d, want %d", c.GetAccountIndex(), testAccountIndex)
	}
	if c.GetApiKeyIndex() != testAPIKeyIndex {
		t.Errorf("apiKeyIndex = %d, want %d", c.GetApiKeyIndex(), testAPIKeyIndex)
	}
}

func TestSignCancelOrder(t *testing.T) {
	priv, _, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("GenerateAPIKey error: %v", err)
	}
	c := newTestClient(t, priv)
	req := &types.CancelOrderTxReq{MarketIndex: 0, Index: 12345}

	// skipNonce = 1
	tx1, err := c.GetCancelOrderTransaction(req, opsWithSkipNonce(1, testNonce))
	if err != nil {
		t.Fatalf("GetCancelOrderTransaction (skipNonce=1) failed: %v", err)
	}
	if tx1.GetTxType() != txtypes.TxTypeL2CancelOrder {
		t.Errorf("txType = %d, want %d", tx1.GetTxType(), txtypes.TxTypeL2CancelOrder)
	}
	if tx1.AccountIndex != testAccountIndex {
		t.Errorf("AccountIndex = %d, want %d", tx1.AccountIndex, testAccountIndex)
	}
	if tx1.ApiKeyIndex != testAPIKeyIndex {
		t.Errorf("ApiKeyIndex = %d, want %d", tx1.ApiKeyIndex, testAPIKeyIndex)
	}
	if tx1.MarketIndex != 0 {
		t.Errorf("MarketIndex = %d, want 0", tx1.MarketIndex)
	}
	if tx1.Index != 12345 {
		t.Errorf("Index = %d, want 12345", tx1.Index)
	}
	if tx1.Nonce != testNonce {
		t.Errorf("Nonce = %d, want %d", tx1.Nonce, testNonce)
	}
	if len(tx1.Sig) == 0 {
		t.Error("Sig should not be empty")
	}
	assertSkipNonce(t, "SignCancelOrder(skipNonce=1)", tx1.L2TxAttributes, true)

	tx2, err := c.GetCancelOrderTransaction(req, opsWithSkipNonce(0, testNonce))
	if err != nil {
		t.Fatalf("GetCancelOrderTransaction (skipNonce=0) failed: %v", err)
	}
	assertSkipNonce(t, "SignCancelOrder(skipNonce=0)", tx2.L2TxAttributes, false)

	if tx1.SignedHash == tx2.SignedHash {
		t.Error("skipNonce flag should affect the signed tx hash, but hashes are identical")
	}
}

func TestSignCancelAllOrders(t *testing.T) {
	priv, _, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("GenerateAPIKey error: %v", err)
	}
	c := newTestClient(t, priv)
	req := &types.CancelAllOrdersTxReq{TimeInForce: 0, Time: 0}

	tx, err := c.GetCancelAllOrdersTransaction(req, opsWithSkipNonce(1, testNonce))
	if err != nil {
		t.Fatalf("GetCancelAllOrdersTransaction failed: %v", err)
	}
	if tx.GetTxType() != txtypes.TxTypeL2CancelAllOrders {
		t.Errorf("txType = %d, want %d", tx.GetTxType(), txtypes.TxTypeL2CancelAllOrders)
	}
	if tx.TimeInForce != 0 {
		t.Errorf("TimeInForce = %d, want 0", tx.TimeInForce)
	}
	if tx.Time != 0 {
		t.Errorf("Time = %d, want 0", tx.Time)
	}
	assertSkipNonce(t, "SignCancelAllOrders(skipNonce=1)", tx.L2TxAttributes, true)
}

func TestSignCreateOrder(t *testing.T) {
	priv, _, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("GenerateAPIKey error: %v", err)
	}
	c := newTestClient(t, priv)

	req := &types.CreateOrderTxReq{
		MarketIndex:      0,
		ClientOrderIndex: 1,
		BaseAmount:       1000,
		Price:            50000,
		IsAsk:            0,
		Type:             0,
		TimeInForce:      0,
		ReduceOnly:       0,
		TriggerPrice:     0,
		OrderExpiry:      0,
	}
	tx, err := c.GetCreateOrderTransaction(req, opsWithSkipNonce(1, testNonce))
	if err != nil {
		t.Fatalf("GetCreateOrderTransaction failed: %v", err)
	}
	if tx.GetTxType() != txtypes.TxTypeL2CreateOrder {
		t.Errorf("txType = %d, want %d", tx.GetTxType(), txtypes.TxTypeL2CreateOrder)
	}
	if tx.MarketIndex != 0 {
		t.Errorf("MarketIndex = %d, want 0", tx.MarketIndex)
	}
	if tx.ClientOrderIndex != 1 {
		t.Errorf("ClientOrderIndex = %d, want 1", tx.ClientOrderIndex)
	}
	if tx.BaseAmount != 1000 {
		t.Errorf("BaseAmount = %d, want 1000", tx.BaseAmount)
	}
	if tx.Price != 50000 {
		t.Errorf("Price = %d, want 50000", tx.Price)
	}
	assertSkipNonce(t, "SignCreateOrder(skipNonce=1)", tx.L2TxAttributes, true)
}

func TestSignCreateSubAccount(t *testing.T) {
	priv, _, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("GenerateAPIKey error: %v", err)
	}
	c := newTestClient(t, priv)

	tx, err := c.GetCreateSubAccountTransaction(opsWithSkipNonce(1, testNonce))
	if err != nil {
		t.Fatalf("GetCreateSubAccountTransaction failed: %v", err)
	}
	if tx.GetTxType() != txtypes.TxTypeL2CreateSubAccount {
		t.Errorf("txType = %d, want %d", tx.GetTxType(), txtypes.TxTypeL2CreateSubAccount)
	}
	if tx.AccountIndex != testAccountIndex {
		t.Errorf("AccountIndex = %d, want %d", tx.AccountIndex, testAccountIndex)
	}
	if tx.Nonce != testNonce {
		t.Errorf("Nonce = %d, want %d", tx.Nonce, testNonce)
	}
	assertSkipNonce(t, "SignCreateSubAccount(skipNonce=1)", tx.L2TxAttributes, true)
}

func TestSignUpdateLeverage(t *testing.T) {
	priv, _, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("GenerateAPIKey error: %v", err)
	}
	c := newTestClient(t, priv)

	req := &types.UpdateLeverageTxReq{
		MarketIndex:           0,
		InitialMarginFraction: 100,
		MarginMode:            0,
	}
	tx, err := c.GetUpdateLeverageTransaction(req, opsWithSkipNonce(1, testNonce))
	if err != nil {
		t.Fatalf("GetUpdateLeverageTransaction failed: %v", err)
	}
	if tx.GetTxType() != txtypes.TxTypeL2UpdateLeverage {
		t.Errorf("txType = %d, want %d", tx.GetTxType(), txtypes.TxTypeL2UpdateLeverage)
	}
	if tx.MarketIndex != 0 {
		t.Errorf("MarketIndex = %d, want 0", tx.MarketIndex)
	}
	if tx.InitialMarginFraction != 100 {
		t.Errorf("InitialMarginFraction = %d, want 100", tx.InitialMarginFraction)
	}
	assertSkipNonce(t, "SignUpdateLeverage(skipNonce=1)", tx.L2TxAttributes, true)
}

func TestSignCreateGroupedOrders(t *testing.T) {
	priv, _, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("GenerateAPIKey error: %v", err)
	}
	c := newTestClient(t, priv)

	const expiry int64 = 7 * 24 * 60 * 60 * 1000

	req := &types.CreateGroupedOrdersTxReq{
		GroupingType: 1,
		Orders: []*types.CreateOrderTxReq{
			{
				MarketIndex: 0, ClientOrderIndex: 0, BaseAmount: 1000, Price: 50000,
				IsAsk: 0, Type: 0, TimeInForce: 1, ReduceOnly: 0, TriggerPrice: 0, OrderExpiry: expiry,
			},
			{
				MarketIndex: 0, ClientOrderIndex: 0, BaseAmount: 0, Price: 51000,
				IsAsk: 1, Type: 4, TimeInForce: 0, ReduceOnly: 1, TriggerPrice: 49000, OrderExpiry: expiry,
			},
		},
	}

	tx, err := c.GetCreateGroupedOrdersTransaction(req, opsWithSkipNonce(1, testNonce))
	if err != nil {
		t.Fatalf("GetCreateGroupedOrdersTransaction failed: %v", err)
	}
	if tx.GetTxType() != txtypes.TxTypeL2CreateGroupedOrders {
		t.Errorf("txType = %d, want %d", tx.GetTxType(), txtypes.TxTypeL2CreateGroupedOrders)
	}
	if tx.GroupingType != 1 {
		t.Errorf("GroupingType = %d, want 1", tx.GroupingType)
	}
	if len(tx.Orders) != 2 {
		t.Fatalf("Orders len = %d, want 2", len(tx.Orders))
	}
	if tx.Orders[0].TimeInForce != 1 {
		t.Errorf("Orders[0].TimeInForce = %d, want 1", tx.Orders[0].TimeInForce)
	}
	if tx.Orders[1].Type != 4 {
		t.Errorf("Orders[1].Type = %d, want 4", tx.Orders[1].Type)
	}
	if tx.Orders[1].TriggerPrice != 49000 {
		t.Errorf("Orders[1].TriggerPrice = %d, want 49000", tx.Orders[1].TriggerPrice)
	}
	assertSkipNonce(t, "SignCreateGroupedOrders(skipNonce=1)", tx.L2TxAttributes, true)
}

func TestGetChangePubKeyTransactionNilApiClient(t *testing.T) {
	priv, _, errr := GenerateSchnorrAPIKey()
	if errr != nil {
		t.Fatalf("GenerateAPIKey error: %v", errr)
	}
	c := newTestClient(t, priv)

	nonce := testNonce
	_, err := c.GetChangePubKeyTransaction(
		types.ChangePubKeyReqFromBytes(c.keyManager.PubKeyBytes()),
		&types.TransactOpts{Nonce: &nonce},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// The expected hashes are the ones the exchange computes for the same transactions.
func TestSignMMP(t *testing.T) {
	priv, _, err := GenerateAPIKey()
	if err != nil {
		t.Fatalf("GenerateAPIKey error: %v", err)
	}
	c, err := NewTxClient(nil, priv, 1000, 3, 300)
	if err != nil {
		t.Fatalf("NewTxClient failed: %v", err)
	}
	ops := func(nonce int64, attr *types.L2TxAttributes) *types.TransactOpts {
		return &types.TransactOpts{Nonce: &nonce, ExpiredAt: 1800000000000, TxAttributes: attr}
	}
	isMMP := uint8(1)
	mmpAttr := &types.L2TxAttributes{IsMMP: &isMMP}

	set, err := c.GetSetMMPTransaction(&types.SetMMPTxReq{
		SystemAssetIndex: 1, WindowMs: 1000, FrozenTimeMs: 5000, QtyLimit: 25000, NetDeltaLimit: 5000, AbsVegaLimit: 3000000,
	}, ops(11, nil))
	if err != nil {
		t.Fatalf("GetSetMMPTransaction failed: %v", err)
	}
	if want := "e37b37cafd41e61384d936d13326605030c65b17179b7714130c0c3c3541a0715837296a40365dca"; set.SignedHash != want {
		t.Errorf("L2SetMMP hash = %s, want %s", set.SignedHash, want)
	}

	reset, err := c.GetResetMMPTransaction(&types.ResetMMPTxReq{SystemAssetIndex: 1}, ops(12, nil))
	if err != nil {
		t.Fatalf("GetResetMMPTransaction failed: %v", err)
	}
	if want := "d65fcfa77ace27c34eb2544d42e3fcf3313c2bacf833a8a64687d532a02d668fb67e1bdd9a969519"; reset.SignedHash != want {
		t.Errorf("L2ResetMMP hash = %s, want %s", reset.SignedHash, want)
	}

	order := &types.CreateOrderTxReq{
		MarketIndex: 5001, ClientOrderIndex: 77, BaseAmount: 150, Price: 475, IsAsk: 1,
		Type: txtypes.LimitOrder, TimeInForce: txtypes.PostOnly, OrderExpiry: 1800000000000,
	}
	create, err := c.GetCreateOrderTransaction(order, ops(13, mmpAttr))
	if err != nil {
		t.Fatalf("GetCreateOrderTransaction with IsMMP failed: %v", err)
	}
	if want := "3308a9cfdb24874c3f756570d850ffb58df8fb8a3c25e8ed92c0852676424e62233370569232d714"; create.SignedHash != want {
		t.Errorf("L2CreateOrder with IsMMP hash = %s, want %s", create.SignedHash, want)
	}

	order.TimeInForce = txtypes.GoodTillTime
	if _, err := c.GetCreateOrderTransaction(order, ops(13, mmpAttr)); err != txtypes.ErrMMPInvalidOrderType {
		t.Errorf("IsMMP on a good till time order: err = %v, want %v", err, txtypes.ErrMMPInvalidOrderType)
	}
	modify := &types.ModifyOrderTxReq{MarketIndex: 5001, Index: 77, BaseAmount: 150, Price: 475}
	if _, err := c.GetModifyOrderTransaction(modify, ops(13, mmpAttr)); err != txtypes.ErrMMPInvalidOrderType {
		t.Errorf("IsMMP on a modify: err = %v, want %v", err, txtypes.ErrMMPInvalidOrderType)
	}
}
