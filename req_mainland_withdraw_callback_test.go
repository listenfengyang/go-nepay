package go_nepay

import (
	"testing"
)

func TestMainlandWithdrawCallback(t *testing.T) {
	vLog := VLog{}
	cli := NewMainlandClient(vLog, &NePayMainlandInitParams{
		Scode:     "S00001",
		HashKey:   "1234qwer",
		HashIv:    "5678asdf",
		NoticeUrl: MAINLAND_NOTICE_URL,
		NotifyUrl: MAINLAND_NOTIFY_URL,
	})

	// 使用文档 6.3 节代付成功回调示例数据
	req := GenMainlandWithdrawCallbackDemo()
	err := cli.WithdrawCallback(req, func(cb NePayMainlandWithdrawCallbackReq) error {
		cli.logger.Infof("withdraw callback processed: orderid=%s, status=%s", cb.OrderId, cb.Status)
		return nil
	})
	if err != nil {
		t.Errorf("WithdrawCallback error: %s", err.Error())
		return
	}
	t.Log("WithdrawCallback OK")
}

// GenMainlandWithdrawCallbackDemo 生成代付回调示例（使用文档官方示例）
// 文档 6.3 节：代付成功回调
// hash_key = 1234qwer, hash_iv = 5678asdf
// sign = 039546E6ED9C61B3C6F6B4125CBF879E5921F2637DAF8D61A9B2A986FE10E01F
func GenMainlandWithdrawCallbackDemo() NePayMainlandWithdrawCallbackReq {
	return NePayMainlandWithdrawCallbackReq{
		Scode:    "S00001",
		OrderId:  "20250301140000",
		OrderNo:  "COL202503011400009999",
		Money:    "2000.00",
		Status:   "S", // S=成功，F=失败
		RespCode: "00",
		RespTime: "2025-03-01T14:20:00Z",
		Sign:     "039546E6ED9C61B3C6F6B4125CBF879E5921F2637DAF8D61A9B2A986FE10E01F",
	}
}
