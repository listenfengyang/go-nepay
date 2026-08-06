package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/samber/lo"
	"github.com/spf13/cast"
)

// SignMainland 内地版本签名（SHA256 + hash_key + hash_iv）
// 步骤：
//  1. 移除空值参数, 按参数名排序
//  2. 转成 querystring 并对参数值进行 URL 编码（大写 hex）
//  3. 末尾拼接 &hash_key={hash_key}&hash_iv={hash_iv}
//  4. SHA256 加密后转大写
func SignMainland(params map[string]string, hashKey, hashIv string) (string, error) {
	keys := lo.Keys(params)
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		value := cast.ToString(params[k])
		// 排除 sign 字段和空值
		if k == "sign" || value == "" {
			continue
		}
		encoded := urlEncodeUppercase(value)
		sb.WriteString(fmt.Sprintf("%s=%s&", k, encoded))
	}

	signStr := sb.String()
	signStr += fmt.Sprintf("hash_key=%s&hash_iv=%s", hashKey, hashIv)

	fmt.Printf("[Mainland rawString] %s\n", signStr)

	// SHA256 加密并转大写
	hash := sha256.Sum256([]byte(signStr))
	signResult := strings.ToUpper(hex.EncodeToString(hash[:]))

	fmt.Printf("[Mainland SHA256 sign] %s\n\n", signResult)
	return signResult, nil
}

// VerifyCallbackMainland 内地版本回调验签（SHA256 + hash_key + hash_iv）
func VerifyCallbackMainland(params map[string]interface{}, hashKey, hashIv string) bool {
	keys := lo.Keys(params)
	sort.Strings(keys)

	var sb strings.Builder
	for _, k := range keys {
		value := cast.ToString(params[k])
		// 排除 sign 字段和空值
		if k == "sign" || value == "" {
			continue
		}
		encoded := urlEncodeUppercase(value)
		sb.WriteString(fmt.Sprintf("%s=%s&", k, encoded))
	}

	signStr := sb.String()
	signStr += fmt.Sprintf("hash_key=%s&hash_iv=%s", hashKey, hashIv)

	fmt.Printf("[Mainland Callback rawString] %s\n", signStr)

	// SHA256 加密并转大写
	hash := sha256.Sum256([]byte(signStr))
	signResult := strings.ToUpper(hex.EncodeToString(hash[:]))

	fmt.Printf("[Mainland Callback SHA256 sign] %s\n", signResult)
	fmt.Printf("[Mainland Callback received sign] %s\n\n", params["sign"])

	receivedSign := cast.ToString(params["sign"])
	return strings.EqualFold(signResult, receivedSign)
}

// urlEncodeUppercase 对字符串进行 URL 编码，确保 hex 字母大写（符合 RFC 3986）
func urlEncodeUppercase(s string) string {
	encoded := url.QueryEscape(s)
	// url.QueryEscape 已经产生大写 hex，直接返回即可
	// 若需要保险起见，也可以用正则转大写
	return encoded
}
