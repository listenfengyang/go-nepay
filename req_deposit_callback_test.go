package go_nepay

import (
	"fmt"
	"testing"
)

type VLog struct {
}

func (l VLog) Debugf(format string, args ...interface{}) {
	fmt.Printf(format+"\n", args...)
}
func (l VLog) Infof(format string, args ...interface{}) {
	fmt.Printf(format+"\n", args...)
}
func (l VLog) Warnf(format string, args ...interface{}) {
	fmt.Printf(format+"\n", args...)
}
func (l VLog) Errorf(format string, args ...interface{}) {
	fmt.Printf(format+"\n", args...)
}

func TestCallback(t *testing.T) {
	vLog := VLog{}
	//构造client
	cli := NewClient(vLog, &NePayInitParams{
		MerchantInfo:      MerchantInfo{MERCHANT_ID, ACCESS_KEY},
		DepositUrl:        DEPOSIT_URL,
		WithdrawUrl:       WITHDRAW_URL,
		NotifyUrl:         NOTIFY_URL,
		WithdrawNotifyUrl: WITHDRAW_NOTIFY_URL,
	})

	err := cli.DepositCallback(GenCallbackRequestDemo(), func(NePayCallbackReq) error { return nil })
	if err != nil {
		cli.logger.Errorf("Error:%s", err.Error())
		return
	}
	cli.logger.Infof("resp:%+v\n", err)
}

// {\"data\":{\"order_number\":\"202602060808160273\",\"system_order_number\":\"GX20260206140816639893\",\"username\":\"CPT01\",\"amount\":\"2205.00\",\"status\":5,\"sign\":\"3edd86a4daf46ccac3b4b28296f282f7\"},\"http_status_code\":200,\"error_code\":0,\"message\":\"\\u5f02\\u6b65\\u56de\\u8c03\"}
func GenCallbackRequestDemo() NePayCallbackReq {
	return NePayCallbackReq{
		Data: CallbackData{
			OrderNumber:       "202602060808160273",
			SystemOrderNumber: "GX20260206140816639893",
			UserName:          "CPT01",
			Amount:            "2205.00",
			Status:            5,
			Sign:              "3edd86a4daf46ccac3b4b28296f282f7",
		},
		HttpStatusCode: 200,
		ErrorCode:      0,
		Message:        "u5f02u6b65u56deu8c03",
	}
}
