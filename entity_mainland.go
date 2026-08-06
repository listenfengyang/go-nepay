package go_nepay

// NePayMainlandInitParams 内地版本初始化参数
type NePayMainlandInitParams struct {
	Scode     string `json:"scode" mapstructure:"scode" yaml:"scode"`             // 商家代号
	HashKey   string `json:"hashKey" mapstructure:"hashKey" yaml:"hashKey"`       // 签名 hash_key
	HashIv    string `json:"hashIv" mapstructure:"hashIv" yaml:"hashIv"`          // 签名 hash_iv
	NoticeUrl string `json:"noticeUrl" mapstructure:"noticeUrl" yaml:"noticeUrl"` // 代收异步通知地址
	NotifyUrl string `json:"notifyUrl" mapstructure:"notifyUrl" yaml:"notifyUrl"` // 代付异步通知地址（notifyurl）
}

// ============================================================
// 代收（入金）
// ============================================================

// NePayMainlandDepositReq 内地版本代收请求
// POST https://nepay69.cc/api/pay/create
// Content-Type: application/x-www-form-urlencoded
type NePayMainlandDepositReq struct {
	OrderId     string `json:"orderid" mapstructure:"orderid"`         // 商家交易序号（唯一，最多50字）
	PayType     string `json:"paytype" mapstructure:"paytype"`         // 支付方式（如：card_to_card、qr_pay、mobile_h5、ewallet、gateway）
	Amount      string `json:"amount" mapstructure:"amount"`           // 支付金额（以元为单位，支持整数或最多两位小数）
	Currency    string `json:"currency" mapstructure:"currency"`       // 支付币别（预设：CNY）
	UserId      string `json:"userid" mapstructure:"userid"`           // 用户编号或账号
	AccountName string `json:"accountname" mapstructure:"accountname"` // 付款人姓名（必填，须为真实姓名）
	NoticeUrl   string `json:"noticeurl" mapstructure:"noticeurl"`     // 商家接收交易结果网址（异步）
	// 以下为选填
	ProductName   string `json:"productname,omitempty" mapstructure:"productname"`     // 商品名称
	Memo          string `json:"memo,omitempty" mapstructure:"memo"`                   // 备注
	CallbackUrl   string `json:"callbackurl,omitempty" mapstructure:"callbackurl"`     // 重定向地址
	PayerAccount  string `json:"payeraccount,omitempty" mapstructure:"payeraccount"`   // 付款人账号
	PayerBank     string `json:"payerbank,omitempty" mapstructure:"payerbank"`         // 指定付款银行代码
	PayerPhone    string `json:"payerphone,omitempty" mapstructure:"payerphone"`       // 付款人手机号
	PayerEmail    string `json:"payeremail,omitempty" mapstructure:"payeremail"`       // 付款人电子邮件
	PayerBirthday string `json:"payerbirthday,omitempty" mapstructure:"payerbirthday"` // 付款人出生日期 YYYY-MM-DD
	ClientIp      string `json:"client_ip,omitempty" mapstructure:"client_ip"`         // 客户端 IP
	// 固定值，由 SDK 自动填充
	// RedirectPage string `json:"redirectpage" mapstructure:"redirectpage"` // 同步回复模式（固定值："0"）
	// Scode        string `json:"scode" mapstructure:"scode"`               // 由 SDK 自动填充
	// Sign         string `json:"sign" mapstructure:"sign"`                 // 由 SDK 自动填充
}

// NePayMainlandDepositRsp 内地版本代收同步回复
type NePayMainlandDepositRsp struct {
	Status      string `json:"status"`      // 状态：1=成功，-1=失败
	RespCode    string `json:"respcode"`    // 请求结果代码：00=成功
	RespMsg     string `json:"respmsg"`     // 请求结果讯息
	Scode       string `json:"scode"`       // 厂商编号
	OrderId     string `json:"orderid"`     // 商家交易序号
	OrderNo     string `json:"orderno"`     // 本系统交易序号
	PayType     string `json:"paytype"`     // 支付方式
	Amount      string `json:"amount"`      // 支付金额
	ProductName string `json:"productname"` // 商品名称
	Currency    string `json:"currency"`    // 支付币别
	Memo        string `json:"memo"`        // 备注
	Url         string `json:"url"`         // 跳转地址
	// 以下为自建收款页专属字段（启用后才返回）
	BankName       string                    `json:"bankname"`        // 收款银行名称
	BankNo         string                    `json:"bankno"`          // 收款银行账号
	AcctName       string                    `json:"acctname"`        // 收款户名
	QuUrl          string                    `json:"qu_url"`          // 附加收款链接/收款二维码
	FloatingAmount interface{}               `json:"floatingamount"`  // 下浮金额（API 可能返回 number 或 string）
	Payee          *MainlandDepositPayeeInfo `json:"payee,omitempty"` // 收款信息对象
	PayeeAmount    interface{}               `json:"payee_amount"`    // 用户实际应转账金额（API 可能返回 number 或 string）
	ValidSeconds   interface{}               `json:"valid_seconds"`   // 有效时长（秒，API 可能返回 number 或 string）
	ExpiresAt      string                    `json:"expires_at"`      // 到期时间
	ExpiresIn      interface{}               `json:"expires_in"`      // 剩余有效秒数（API 可能返回 number 或 string）
	Proof          *MainlandDepositProofInfo `json:"proof,omitempty"` // 凭证上传规则
}

// MainlandDepositPayeeInfo 收款信息
type MainlandDepositPayeeInfo struct {
	Type       string `json:"type"`        // 收款方式：bank_card=银行卡，alipay=支付宝
	Name       string `json:"name"`        // 收款人姓名
	Account    string `json:"account"`     // 收款账号
	Bank       string `json:"bank"`        // 收款银行
	BankBranch string `json:"bank_branch"` // 开户支行
	Province   string `json:"province"`    // 开户省份
	City       string `json:"city"`        // 开户城市
	Remark     string `json:"remark"`      // 转账附言
	QrUrl      string `json:"qr_url"`      // 收款二维码地址
}

// MainlandDepositProofInfo 凭证上传规则
type MainlandDepositProofInfo struct {
	Required  bool     `json:"required"`    // 是否要求上传凭证
	Relayed   bool     `json:"relayed"`     // 凭证是否转交通道
	Max       int      `json:"max"`         // 最多可上传张数
	Accept    []string `json:"accept"`      // 允许的文件扩展名
	MaxSizeMb int      `json:"max_size_mb"` // 单个文件大小上限（MB）
}

// ============================================================
// 代收异步回调（入金回调）
// ============================================================

// NePayMainlandDepositCallbackReq 内地版本代收异步回调
// Content-Type: application/json
type NePayMainlandDepositCallbackReq struct {
	Scode        string `json:"scode"`         // 厂商编号
	OrderId      string `json:"orderid"`       // 商家交易序号
	OrderNo      string `json:"orderno"`       // 本系统交易序号
	PayType      string `json:"paytype"`       // 支付方式
	Amount       string `json:"amount"`        // 支付金额
	ProductName  string `json:"productname"`   // 商品名称
	Currency     string `json:"currency"`      // 支付币别
	Memo         string `json:"memo"`          // 备注
	RespTime     string `json:"resptime"`      // 交易完成时间（UTC ISO 8601）
	Status       string `json:"status"`        // 交易结果：1=成功，-1=失败（v3 字符串；v1/v2 整数）
	RespCode     string `json:"respcode"`      // 交易讯息代码
	TxId         string `json:"txid"`          // hash
	CreditAmount string `json:"credit_amount"` // 进位调整后金额
	Sign         string `json:"sign"`          // 验证码（SHA256）
}

// ============================================================
// 代付（出金）
// ============================================================

// NePayMainlandWithdrawReq 内地版本代付请求
// POST https://nepay69.cc/api/collect/create
// Content-Type: application/json
type NePayMainlandWithdrawReq struct {
	OrderId     string `json:"orderid"`     // 商家交易序号（唯一，最多50字）
	Money       string `json:"money"`       // 支付金额（以元为单位，支持整数或最多两位小数）
	Currency    string `json:"currency"`    // 币别（预设：CNY）
	AccountNo   string `json:"accountno"`   // 会员账号/卡号/银行账号
	AccountName string `json:"accountname"` // 持卡人姓名（须为真实姓名）
	NotifyUrl   string `json:"notifyurl"`   // 商家接收出金结果网址（异步）
	// 以下为选填或特定条件必填
	BankName   string `json:"bankname,omitempty"`    // 银行名称（CNY 必填）
	BranchName string `json:"branch_name,omitempty"` // 分行名称
	BankNo     string `json:"bankno,omitempty"`      // 银行代码（THB/VND/KRW 必填）
	PayeePhone string `json:"payeephone,omitempty"`  // 收款人手机号
	PayType    string `json:"paytype,omitempty"`     // 支付方式（card_to_card 或 payment_to_payment，默认 card_to_card）
	// Scode    string `json:"scode"`                  // 由 SDK 自动填充
	// Sign     string `json:"sign"`                   // 由 SDK 自动填充
}

// NePayMainlandWithdrawRsp 内地版本代付请求回复
type NePayMainlandWithdrawRsp struct {
	Prc     string `json:"prc"`     // 状态：1=成功，-1=失败
	ErrCode string `json:"errcode"` // 请求结果代码：00=成功
	Msg     string `json:"msg"`     // 请求结果讯息
	OrderNo string `json:"orderno"` // 本系统交易序号（未成功则为空）
}

// ============================================================
// 代付异步回调（出金回调）
// ============================================================

// NePayMainlandWithdrawCallbackReq 内地版本代付异步回调
// Content-Type: application/json
type NePayMainlandWithdrawCallbackReq struct {
	Scode    string `json:"scode"`    // 厂商编号
	OrderId  string `json:"orderid"`  // 商家交易序号
	OrderNo  string `json:"orderno"`  // 本系统交易序号
	Money    string `json:"money"`    // 代付金额
	Status   string `json:"status"`   // 代付结果：S=成功，F=失败
	RespCode string `json:"respcode"` // 交易讯息代码
	RespTime string `json:"resptime"` // 出金完成时间（UTC ISO 8601）
	Sign     string `json:"sign"`     // 验证码（SHA256）
}
