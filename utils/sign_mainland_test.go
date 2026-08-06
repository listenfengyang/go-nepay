package utils

import (
	"testing"
)

// TestSignMainland 验证内地版本 SHA256 签名
// 使用文档 6.2 节中的官方示例数据：
// hash_key = 1234qwer, hash_iv = 5678asdf
// 预期签名 = C9167262CCE69C3F5EC500A97990047EEA672CF937A8F426BE8C211B763A9B49
func TestSignMainland(t *testing.T) {
	params := map[string]string{
		"money":    "100.00",
		"respcode": "00",
		"orderid":  "20190227184212",
		"orderno":  "20190227000009",
		"scode":    "S00001",
		"status":   "S",
		"resptime": "2019-08-28T20:20:00Z",
	}
	hashKey := "1234qwer"
	hashIv := "5678asdf"

	// 文档官方预期结果
	expectedSign := "C9167262CCE69C3F5EC500A97990047EEA672CF937A8F426BE8C211B763A9B49"

	sign, err := SignMainland(params, hashKey, hashIv)
	if err != nil {
		t.Fatalf("SignMainland error: %v", err)
	}

	if sign != expectedSign {
		t.Errorf("sign mismatch:\n  got:      %s\n  expected: %s", sign, expectedSign)
	} else {
		t.Logf("SignMainland OK: %s", sign)
	}
}

// TestSignMainland_DepositCallback 验证代收回调签名（文档 6.3 节示例）
// 代收成功回调
func TestSignMainland_DepositCallback(t *testing.T) {
	// 代收成功回调（来自文档 6.3）
	params := map[string]interface{}{
		"scode":         "S00001",
		"orderid":       "20250301120000",
		"orderno":       "PAY202503011200001234",
		"paytype":       "qr_pay",
		"amount":        "1000.00",
		"productname":   "", // 空值，验签时排除
		"currency":      "CNY",
		"memo":          "", // 空值，验签时排除
		"resptime":      "2025-03-01T12:05:30Z",
		"status":        "S",
		"respcode":      "00",
		"txid":          "TXN20250301ABC123",
		"credit_amount": "1000.00",
		"sign":          "C12C643D9DBBCD669FC021A92A86A4BFE5AEDC7B6DE99B451FC8C6BC7774A42F",
	}
	hashKey := "1234qwer"
	hashIv := "5678asdf"

	result := VerifyCallbackMainland(params, hashKey, hashIv)
	if !result {
		t.Error("VerifyCallbackMainland deposit success callback: expected true, got false")
	} else {
		t.Log("VerifyCallbackMainland deposit success callback: OK")
	}
}

// TestSignMainland_WithdrawCallback 验证代付回调签名（文档 6.3 节示例）
// 代付成功回调
func TestSignMainland_WithdrawCallback(t *testing.T) {
	params := map[string]interface{}{
		"scode":    "S00001",
		"orderid":  "20250301140000",
		"orderno":  "COL202503011400009999",
		"money":    "2000.00",
		"status":   "S",
		"respcode": "00",
		"resptime": "2025-03-01T14:20:00Z",
		"sign":     "039546E6ED9C61B3C6F6B4125CBF879E5921F2637DAF8D61A9B2A986FE10E01F",
	}
	hashKey := "1234qwer"
	hashIv := "5678asdf"

	result := VerifyCallbackMainland(params, hashKey, hashIv)
	if !result {
		t.Error("VerifyCallbackMainland withdraw success callback: expected true, got false")
	} else {
		t.Log("VerifyCallbackMainland withdraw success callback: OK")
	}
}

// TestSignMainland_WithdrawFailCallback 验证代付失败回调（resptime 为空值，应排除）
func TestSignMainland_WithdrawFailCallback(t *testing.T) {
	params := map[string]interface{}{
		"scode":    "S00001",
		"orderid":  "20250301150000",
		"orderno":  "COL202503011500001111",
		"money":    "3000.00",
		"status":   "F",
		"respcode": "20",
		"resptime": "", // 空值，签名时排除
		"sign":     "D7144ED9AB29EE3A87BAF8BDE38D474A0D6DC4C8EA1B7352FD18099938FC239A",
	}
	hashKey := "1234qwer"
	hashIv := "5678asdf"

	result := VerifyCallbackMainland(params, hashKey, hashIv)
	if !result {
		t.Error("VerifyCallbackMainland withdraw fail callback: expected true, got false")
	} else {
		t.Log("VerifyCallbackMainland withdraw fail callback: OK")
	}
}
