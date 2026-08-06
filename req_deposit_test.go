package go_nepay

import (
	"testing"
)

func TestDeposit(t *testing.T) {
	vLog := VLog{}
	//构造client
	cli := NewClient(vLog, &NePayInitParams{
		MerchantInfo:      MerchantInfo{MERCHANT_ID, ACCESS_KEY},
		DepositUrl:        DEPOSIT_URL,
		WithdrawUrl:       WITHDRAW_URL,
		NotifyUrl:         NOTIFY_URL,
		ReturnUrl:         RETURN_URL,
		WithdrawNotifyUrl: WITHDRAW_NOTIFY_URL,
	})
	//发请求
	resp, err := cli.Deposit(GenDepositRequestDemo())
	if err != nil {
		cli.logger.Errorf("err:%s\n", err.Error())
		return
	}
	cli.logger.Infof("resp:%+v\n", resp)
}

// {
// "amount": "2940",
// "channel_code": "QR_ALIPAY",
// "client_ip": "10.16.67.114",
// "notify_url": "https://api-test.logtec.dev/fapi/payment/psp/public/nepay/deposit/back",
// "order_number": "202602060749370546",
// "real_name": "jane jane",
// "return_url": "https://cpta.supermarkets.com",
// "sign": "bbfbfec858d6d9700931cb3c368b588e",
// "username": "CPT01"
// }
func GenDepositRequestDemo() NePayDepositReq {
	return NePayDepositReq{
		Amount:      "2940",
		OrderNumber: "2026020583523667257",
		RealName:    "jane jane",
		ClientIp:    "10.16.67.114",
	}
}
