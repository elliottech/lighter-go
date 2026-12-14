package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
)

func (c *client) parseResultStatus(respBody []byte) error {
	resultStatus := &ResultCode{}
	if err := json.Unmarshal(respBody, resultStatus); err != nil {
		return err
	}
	if resultStatus.Code != CodeOK {
		return errors.New(resultStatus.Message)
	}
	return nil
}

func (c *client) getAndParseL2HTTPResponse(path string, params map[string]any, result any) error {
	u, err := url.Parse(c.endpoint)
	if err != nil {
		return err
	}
	u.Path = path

	q := u.Query()
	for k, v := range params {
		q.Set(k, fmt.Sprintf("%v", v))
	}
	u.RawQuery = q.Encode()
	resp, err := httpClient.Get(u.String())
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return errors.New(string(body))
	}
	if err = c.parseResultStatus(body); err != nil {
		return err
	}
	if err := json.Unmarshal(body, result); err != nil {
		return err
	}
	return nil
}

func (c *client) GetNextNonce(accountIndex int64, apiKeyIndex uint8) (int64, error) {
	result := &NextNonce{}
	err := c.getAndParseL2HTTPResponse("api/v1/nextNonce", map[string]any{"account_index": accountIndex, "api_key_index": apiKeyIndex}, result)
	if err != nil {
		return -1, err
	}
	return result.Nonce, nil
}

type apiKeyCacheKey struct {
	accountIndex int64
	apiKeyIndex  uint8
}

type cachedApiKey struct {
	publicKey string
	keyType   uint8
}

var (
	apiKeyCacheMu sync.RWMutex
	apiKeyCache   = make(map[apiKeyCacheKey]cachedApiKey)
)

func (c *client) GetApiKey(accountIndex int64, apiKeyIndex uint8) (string, uint8, error) {
	cacheKey := apiKeyCacheKey{accountIndex: accountIndex, apiKeyIndex: apiKeyIndex}

	apiKeyCacheMu.RLock()
	if cached, ok := apiKeyCache[cacheKey]; ok {
		apiKeyCacheMu.RUnlock()
		return cached.publicKey, cached.keyType, nil
	}
	apiKeyCacheMu.RUnlock()

	result := &AccountApiKeys{}
	if err := c.getAndParseL2HTTPResponse("api/v1/apikeys", map[string]any{"account_index": accountIndex}, result); err != nil {
		return "", 0, err
	}

	apiKeyCacheMu.Lock()
	for k := range apiKeyCache {
		if k.accountIndex == accountIndex {
			delete(apiKeyCache, k)
		}
	}
	for _, apiKey := range result.ApiKeys {
		apiKeyCache[apiKeyCacheKey{accountIndex: accountIndex, apiKeyIndex: apiKey.ApiKeyIndex}] = cachedApiKey{publicKey: apiKey.PublicKey, keyType: apiKey.KeyType}
	}
	key, ok := apiKeyCache[cacheKey]
	apiKeyCacheMu.Unlock()
	if !ok {
		return "", 0, fmt.Errorf("no api key returned for index %d", apiKeyIndex)
	}
	return key.publicKey, key.keyType, nil
}

func (c *client) InvalidateApiKeys(accountIndex int64) {
	apiKeyCacheMu.Lock()
	defer apiKeyCacheMu.Unlock()
	for k := range apiKeyCache {
		if k.accountIndex == accountIndex {
			delete(apiKeyCache, k)
		}
	}
}
