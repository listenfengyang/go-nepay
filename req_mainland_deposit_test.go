package go_nepay

import (
	"testing"
)

func TestMainlandDeposit(t *testing.T) {
	vLog := VLog{}
	cli := NewMainlandClient(vLog, &NePayMainlandInitParams{
		Scode:     MAINLAND_SCODE,
		HashKey:   MAINLAND_HASH_KEY,
		HashIv:    MAINLAND_HASH_IV,
		NoticeUrl: MAINLAND_NOTICE_URL,
		NotifyUrl: MAINLAND_NOTIFY_URL,
	})
	cli.SetDebugMode(true)

	resp, err := cli.Deposit(GenMainlandDepositRequestDemo())
	if err != nil {
		cli.logger.Errorf("err:%s\n", err.Error())
		return
	}
	cli.logger.Infof("resp:%+v\n", resp)
}

// OTC0793260806075239896993
// GenMainlandDepositRequestDemo 生成代收测试请求
func GenMainlandDepositRequestDemo() NePayMainlandDepositReq {
	return NePayMainlandDepositReq{
		OrderId:     "20260806003",  // 唯一订单号
		PayType:     "card_to_card", // 支付方式
		Amount:      "1005.00",      // 金额
		Currency:    "CNY",          // 币别
		UserId:      "user_001",     // 用户编号
		AccountName: "张三",           // 付款人真实姓名（必填）
		ClientIp:    "10.16.67.114", // 客户端 IP（选填）
	}
}
