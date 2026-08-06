package go_nepay

import (
	"encoding/json"
	"errors"

	"github.com/listenfengyang/go-nepay/utils"
)

// WithdrawCallback 内地版本代付回调验签处理
// 系统以 POST JSON 方式将代付结果推送至商家指定的 notifyurl
// 代付结果：Status = "S" 成功，Status = "F" 失败
// 验签成功后执行 processor，处理完后须回复 "SUCCESS"
func (cli *MainlandClient) WithdrawCallback(req NePayMainlandWithdrawCallbackReq, processor func(NePayMainlandWithdrawCallbackReq) error) error {
	// 将 req 通过 JSON 序列化/反序列化转成 map[string]interface{}
	// 使用 json 标签作为 map key（与签名计算一致）
	reqJSON, err := json.Marshal(req)
	if err != nil {
		return err
	}
	var params map[string]interface{}
	if err = json.Unmarshal(reqJSON, &params); err != nil {
		return err
	}

	// 验证签名（SHA256 + hash_key + hash_iv）
	flag := utils.VerifyCallbackMainland(params, cli.Params.HashKey, cli.Params.HashIv)
	if !flag {
		reqJson, _ := json.Marshal(req)
		cli.logger.Errorf("nepay-mainland withdraw callback verify fail, req: %s", string(reqJson))
		return errors.New("sign verify error")
	}

	// 开始处理业务逻辑
	return processor(req)
}
