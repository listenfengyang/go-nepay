package go_nepay

import (
	"testing"
)

func TestMainlandDepositCallback(t *testing.T) {
	vLog := VLog{}
	cli := NewMainlandClient(vLog, &NePayMainlandInitParams{
		Scode:     "S00001",
		HashKey:   "1234qwer",
		HashIv:    "5678asdf",
		NoticeUrl: MAINLAND_NOTICE_URL,
		NotifyUrl: MAINLAND_NOTIFY_URL,
	})

	// 使用文档 6.3 节代收成功回调示例数据
	req := GenMainlandDepositCallbackDemo()
	err := cli.DepositCallback(req, func(cb NePayMainlandDepositCallbackReq) error {
		cli.logger.Infof("deposit callback processed: orderid=%s, status=%s", cb.OrderId, cb.Status)
		return nil
	})
	if err != nil {
		t.Errorf("DepositCallback error: %s", err.Error())
		return
	}
	t.Log("DepositCallback OK")
}

// GenMainlandDepositCallbackDemo 生成代收回调示例（使用文档官方示例）
// 文档 6.3 节：代收成功回调
// hash_key = 1234qwer, hash_iv = 5678asdf
// sign = C12C643D9DBBCD669FC021A92A86A4BFE5AEDC7B6DE99B451FC8C6BC7774A42F
func GenMainlandDepositCallbackDemo() NePayMainlandDepositCallbackReq {
	return NePayMainlandDepositCallbackReq{
		Scode:        "S00001",
		OrderId:      "20250301120000",
		OrderNo:      "PAY202503011200001234",
		PayType:      "qr_pay",
		Amount:       "1000.00",
		ProductName:  "", // 空值，验签时排除
		Currency:     "CNY",
		Memo:         "", // 空值，验签时排除
		RespTime:     "2025-03-01T12:05:30Z",
		Status:       "S", // S=成功（代收结果 status 字段实际上为 "1"，此处依官方示例用 "S"）
		RespCode:     "00",
		TxId:         "TXN20250301ABC123",
		CreditAmount: "1000.00",
		Sign:         "C12C643D9DBBCD669FC021A92A86A4BFE5AEDC7B6DE99B451FC8C6BC7774A42F",
	}
}
