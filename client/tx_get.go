package client

import (
	"fmt"
	"time"

	schnorr "github.com/elliottech/poseidon_crypto/signature/schnorr"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/elliottech/lighter-go/signer"
	"github.com/elliottech/lighter-go/types"
	"github.com/elliottech/lighter-go/types/txtypes"
)

func (c *TxClient) GetAuthToken(deadline time.Time) (string, error) {
	return types.ConstructAuthToken(c.keyManager, deadline, &types.TransactOpts{
		ApiKeyIndex:      &c.apiKeyIndex,
		FromAccountIndex: &c.accountIndex,
	})
}

func (c *TxClient) GetChangePubKeyTransaction(tx *types.ChangePubKeyReq, ops *types.TransactOpts) (*txtypes.L2ChangePubKeyTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructChangePubKeyTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}

	if !txtypes.IsZeroSchnorrPubKey(txInfo.PubKey) {
		// Non revoke change pubkey transaction must be signed by the new key.
		msgHash, err := txInfo.Hash(c.chainId)
		if err != nil {
			return nil, fmt.Errorf("failed to hash tx info for signature validation. error: %v", err)
		}

		if len(txInfo.Sig) != signer.SchnorrSignatureLength {
			return nil, fmt.Errorf("invalid schnorr signature length: %d", len(txInfo.Sig))
		}

		if err := schnorr.Validate(txInfo.PubKey[:], msgHash, txInfo.Sig); err != nil {
			return nil, fmt.Errorf("failed to validate signature. error: %v", err)
		}
	}

	// Signing a ChangePubKey is a strong signal that this account's
	// server-side pubkey is about to change. Drop cached entries so a
	// subsequent Check refetches from the server.
	if c.apiClient != nil {
		c.apiClient.InvalidateApiKeys(c.accountIndex)
	}
	return txInfo, nil
}

func (c *TxClient) GetChangeECDSAPubKeyTransaction(tx *types.ChangeECDSAPubKeyReq, ops *types.TransactOpts) (*txtypes.L2ChangeECDSAPubKeyTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructChangeECDSAPubKeyTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}

	if !txtypes.IsZeroECDSAPubKey(txInfo.PubKey) {
		// Non revoke change ECDSA pubkey transaction must be signed by the new key.
		msgHash, err := txInfo.Hash(c.chainId)
		if err != nil {
			return nil, fmt.Errorf("failed to hash tx info for signature validation. error: %v", err)
		}
		if len(txInfo.Sig) != signer.ECDSASignatureLength {
			return nil, fmt.Errorf("invalid ecdsa signature length: %d", len(txInfo.Sig))
		}
		if !crypto.VerifySignature(txInfo.PubKey[:], signer.ECDSASigningHash(msgHash), txInfo.Sig) {
			return nil, fmt.Errorf("failed to validate ecdsa signature: the key manager does not hold the installed key")
		}
	}

	if c.apiClient != nil {
		c.apiClient.InvalidateApiKeys(c.accountIndex)
	}
	return txInfo, nil
}

func (c *TxClient) GetCreateSubAccountTransaction(ops *types.TransactOpts) (*txtypes.L2CreateSubAccountTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructCreateSubAccountTx(c.keyManager, c.chainId, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetCreatePublicPoolTransaction(tx *types.CreatePublicPoolTxReq, ops *types.TransactOpts) (*txtypes.L2CreatePublicPoolTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructCreatePublicPoolTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetUpdatePublicPoolTransaction(tx *types.UpdatePublicPoolTxReq, ops *types.TransactOpts) (*txtypes.L2UpdatePublicPoolTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructUpdatePublicPoolTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetTransferTransaction(tx *types.TransferTxReq, ops *types.TransactOpts) (*txtypes.L2TransferTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructTransferTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetWithdrawTransaction(tx *types.WithdrawTxReq, ops *types.TransactOpts) (*txtypes.L2WithdrawTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructWithdrawTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}

	return txInfo, nil
}

func (c *TxClient) GetCreateOrderTransaction(tx *types.CreateOrderTxReq, ops *types.TransactOpts) (*txtypes.L2CreateOrderTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructCreateOrderTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetCreateGroupedOrdersTransaction(tx *types.CreateGroupedOrdersTxReq, ops *types.TransactOpts) (*txtypes.L2CreateGroupedOrdersTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructL2CreateGroupedOrdersTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetCancelOrderTransaction(tx *types.CancelOrderTxReq, ops *types.TransactOpts) (*txtypes.L2CancelOrderTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructL2CancelOrderTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetModifyOrderTransaction(tx *types.ModifyOrderTxReq, ops *types.TransactOpts) (*txtypes.L2ModifyOrderTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}

	txInfo, err := types.ConstructL2ModifyOrderTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}

	return txInfo, nil
}

func (c *TxClient) GetCancelAllOrdersTransaction(tx *types.CancelAllOrdersTxReq, ops *types.TransactOpts) (*txtypes.L2CancelAllOrdersTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructL2CancelAllOrdersTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetMintSharesTransaction(tx *types.MintSharesTxReq, ops *types.TransactOpts) (*txtypes.L2MintSharesTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructMintSharesTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetBurnSharesTransaction(tx *types.BurnSharesTxReq, ops *types.TransactOpts) (*txtypes.L2BurnSharesTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructBurnSharesTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetUpdateLeverageTransaction(tx *types.UpdateLeverageTxReq, ops *types.TransactOpts) (*txtypes.L2UpdateLeverageTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructUpdateLeverageTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetUpdateMarginTransaction(tx *types.UpdateMarginTxReq, ops *types.TransactOpts) (*txtypes.L2UpdateMarginTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructUpdateMarginTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetSetMMPTransaction(tx *types.SetMMPTxReq, ops *types.TransactOpts) (*txtypes.L2SetMMPTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructSetMMPTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetResetMMPTransaction(tx *types.ResetMMPTxReq, ops *types.TransactOpts) (*txtypes.L2ResetMMPTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructResetMMPTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetSetRFQTransaction(tx *types.SetRFQTxReq, ops *types.TransactOpts) (*txtypes.L2SetRFQTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructSetRFQTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetSetRFQQuoteTransaction(tx *types.SetRFQQuoteTxReq, ops *types.TransactOpts) (*txtypes.L2SetRFQQuoteTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructSetRFQQuoteTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetExecuteRFQTransaction(tx *types.ExecuteRFQTxReq, ops *types.TransactOpts) (*txtypes.L2ExecuteRFQTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructExecuteRFQTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetBinaryOptionsOperatorCreateMarketTransaction(tx *types.BinaryOptionsOperatorCreateMarketTxReq, ops *types.TransactOpts) (*txtypes.BinaryOptionsOperatorCreateMarketTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructBinaryOptionsOperatorCreateMarketTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetBinaryOptionsOperatorSettleMarketTransaction(tx *types.BinaryOptionsOperatorSettleMarketTxReq, ops *types.TransactOpts) (*txtypes.BinaryOptionsOperatorSettleMarketTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructBinaryOptionsOperatorSettleMarketTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetBinaryOptionsOperatorUpdateMarketTransaction(tx *types.BinaryOptionsOperatorUpdateMarketTxReq, ops *types.TransactOpts) (*txtypes.BinaryOptionsOperatorUpdateMarketTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructBinaryOptionsOperatorUpdateMarketTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetStakeAssetsTransaction(tx *types.StakeAssetsTxReq, ops *types.TransactOpts) (*txtypes.L2StakeAssetsTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructStakeAssetsTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetUnstakeAssetsTransaction(tx *types.UnstakeAssetsTxReq, ops *types.TransactOpts) (*txtypes.L2UnstakeAssetsTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructUnstakeAssetsTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetApproveIntegratorTx(tx *types.ApproveIntegratorTxReq, ops *types.TransactOpts) (*txtypes.L2ApproveIntegratorTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructApproveIntegratorTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}

	msgHash, _ := txInfo.Hash(c.chainId)
	pk := c.keyManager.PubKeyBytes()
	if c.keyManager.KeyType() == signer.KeyTypeECDSA {
		if !crypto.VerifySignature(pk, signer.ECDSASigningHash(msgHash), txInfo.Sig) {
			return nil, fmt.Errorf("failed to validate signature")
		}
	} else {
		if err := schnorr.Validate(pk, msgHash, txInfo.Sig); err != nil {
			return nil, fmt.Errorf("failed to validate signature. error: %v", err)
		}
	}

	return txInfo, nil
}

func (c *TxClient) GetUpdateAccountConfigTransaction(tx *types.UpdateAccountConfigTxReq, ops *types.TransactOpts) (*txtypes.L2UpdateAccountConfigTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructUpdateAccountConfigTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}

func (c *TxClient) GetUpdateAccountAssetConfigTransaction(tx *types.UpdateAccountAssetConfigTxReq, ops *types.TransactOpts) (*txtypes.L2UpdateAccountAssetConfigTxInfo, error) {
	ops, err := c.FullFillDefaultOps(ops)
	if err != nil {
		return nil, err
	}
	txInfo, err := types.ConstructUpdateAccountAssetConfigTx(c.keyManager, c.chainId, tx, ops)
	if err != nil {
		return nil, err
	}
	return txInfo, nil
}
