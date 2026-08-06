package go_nepay

import (
	"github.com/go-resty/resty/v2"
	"github.com/listenfengyang/go-nepay/utils"
)

// MainlandClient 内地版本 NePay 客户端
// API Host: https://nepay69.cc
// 签名方式：SHA256（非 MD5）
type MainlandClient struct {
	Params *NePayMainlandInitParams

	ryClient  *resty.Client
	debugMode bool
	logger    utils.Logger
}

// NewMainlandClient 创建内地版本客户端
func NewMainlandClient(logger utils.Logger, params *NePayMainlandInitParams) *MainlandClient {
	return &MainlandClient{
		Params:    params,
		ryClient:  resty.New(),
		debugMode: false,
		logger:    logger,
	}
}

// SetDebugMode 设置调试模式
func (cli *MainlandClient) SetDebugMode(debugMode bool) {
	cli.debugMode = debugMode
}
