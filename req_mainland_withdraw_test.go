package go_nepay

import (
	"testing"
)

func TestMainlandWithdraw(t *testing.T) {
	vLog := VLog{}
	cli := NewMainlandClient(vLog, &NePayMainlandInitParams{
		Scode:     MAINLAND_SCODE,
		HashKey:   MAINLAND_HASH_KEY,
		HashIv:    MAINLAND_HASH_IV,
		NoticeUrl: MAINLAND_NOTICE_URL,
		NotifyUrl: MAINLAND_NOTIFY_URL,
	})
	cli.SetDebugMode(true)

	resp, err := cli.Withdraw(GenMainlandWithdrawRequestDemo())
	if err != nil {
		cli.logger.Errorf("err:%s\n", err.Error())
		return
	}
	cli.logger.Infof("resp:%+v\n", resp)
}

// GenMainlandWithdrawRequestDemo 生成代付测试请求
func GenMainlandWithdrawRequestDemo() NePayMainlandWithdrawReq {
	return NePayMainlandWithdrawReq{
		OrderId:     "202608006001",        // 唯一订单号
		Money:       "1000.00",             // 代付金额
		Currency:    "CNY",                 // 币别
		BankName:    "中国建设银行",              // 银行名称（CNY 必填）
		AccountNo:   "6217001234567890123", // 银行账号
		AccountName: "李四",                  // 持卡人真实姓名（必填）
	}
}
