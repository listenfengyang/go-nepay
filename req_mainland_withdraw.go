package go_nepay

import (
	"crypto/tls"
	"encoding/json"
	"fmt"

	jsoniter "github.com/json-iterator/go"
	"github.com/listenfengyang/go-nepay/utils"
)

// Withdraw 内地版本代付（出金）
// POST https://nepay69.cc/api/collect/create
// Content-Type: application/json
func (cli *MainlandClient) Withdraw(req NePayMainlandWithdrawReq) (*NePayMainlandWithdrawRsp, error) {
	rawURL := mainlandWithdrawURL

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

	// 若 req 中未带 notifyurl，使用 Params 中的 NotifyUrl
	if params["notifyurl"] == "" {
		params["notifyurl"] = cli.Params.NotifyUrl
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

	fmt.Printf("[Mainland Withdraw] params: %v\n", params)

	var result NePayMainlandWithdrawRsp

	resp, err := cli.ryClient.
		SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true}).
		SetCloseConnection(true).
		R().
		SetBody(params).
		SetHeaders(getHeaders()).
		SetDebug(cli.debugMode).
		SetResult(&result).
		SetError(&result).
		Post(rawURL)

	restLog, _ := jsoniter.ConfigCompatibleWithStandardLibrary.Marshal(utils.GetRestyLog(resp))
	cli.logger.Infof("PSPResty#nepay-mainland#withdraw->%s", string(restLog))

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
