package go_nepay

import (
	"crypto/tls"
	"encoding/json"
	"fmt"

	jsoniter "github.com/json-iterator/go"
	"github.com/listenfengyang/go-nepay/utils"
)

const (
	mainlandAPIHost     = "https://nepay69.cc"
	mainlandDepositURL  = mainlandAPIHost + "/api/pay/create"
	mainlandWithdrawURL = mainlandAPIHost + "/api/collect/create"
)

// Deposit 内地版本代收（入金）
// POST https://nepay69.cc/api/pay/create
// Content-Type: application/x-www-form-urlencoded
func (cli *MainlandClient) Deposit(req NePayMainlandDepositReq) (*NePayMainlandDepositRsp, error) {
	rawURL := mainlandDepositURL

	// 将 struct 通过 JSON 序列化/反序列化转成 map[string]string（使用 json tag 作为 key）
	reqJSON, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request failed: %w", err)
	}
	var params map[string]string
	if err = json.Unmarshal(reqJSON, &params); err != nil {
		return nil, fmt.Errorf("unmarshal request failed: %w", err)
	}

	// 填充 SDK 自动补充的字段
	params["scode"] = cli.Params.Scode
	params["redirectpage"] = "0" // 固定值：同步回复模式

	// 若 req 中未带 noticeurl，使用 Params 中的 NoticeUrl
	if params["noticeurl"] == "" {
		params["noticeurl"] = cli.Params.NoticeUrl
	}

	// 清理 map 中的零值空字符串（避免污染签名）
	for k, v := range params {
		if v == "" {
			delete(params, k)
		}
	}

	// 生成签名（SHA256）
	signStr, err := utils.SignMainland(params, cli.Params.HashKey, cli.Params.HashIv)
	if err != nil {
		return nil, fmt.Errorf("sign failed: %w", err)
	}
	params["sign"] = signStr

	fmt.Printf("[Mainland Deposit] params: %v\n", params)

	var result NePayMainlandDepositRsp

	resp, err := cli.ryClient.
		SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true}).
		SetCloseConnection(true).
		R().
		SetFormData(params).
		SetHeaders(getMainlandFormHeaders()).
		SetDebug(cli.debugMode).
		SetResult(&result).
		SetError(&result).
		Post(rawURL)

	restLog, _ := jsoniter.ConfigCompatibleWithStandardLibrary.Marshal(utils.GetRestyLog(resp))
	cli.logger.Infof("PSPResty#nepay-mainland#deposit->%s", string(restLog))

	if err != nil {
		return nil, err
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode())
	}

	if resp.Error() != nil {
		return nil, fmt.Errorf("%v, body:%s", resp.Error(), resp.Body())
	}

	return &result, nil
}

// getMainlandFormHeaders 代收接口请求头（application/x-www-form-urlencoded）
func getMainlandFormHeaders() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
		"charset":      "utf-8",
	}
}
