# go-nepay

NePay 支付 SDK，支持两个版本：

- **国际版**（`Client`）：面向新疆等地区客户，使用 MD5 签名
- **内地版**（`MainlandClient`）：面向中国大陆客户，使用 SHA256 签名，API host: `https://nepay69.cc`

---

## 内地版（MainlandClient）

文档地址：https://nepay69.vip/api-doc/api_doc/index_zh

### 初始化

```go
import go_nepay "github.com/listenfengyang/go-nepay"

cli := go_nepay.NewMainlandClient(logger, &go_nepay.NePayMainlandInitParams{
    Scode:     "your_scode",      // 商家代号
    HashKey:   "your_hash_key",   // SHA256 签名 hash_key
    HashIv:    "your_hash_iv",    // SHA256 签名 hash_iv
    NoticeUrl: "https://your-domain.com/nepay/deposit/callback",  // 代收异步通知地址
    NotifyUrl: "https://your-domain.com/nepay/withdraw/callback", // 代付异步通知地址
})
```

### 代收（入金）

POST `https://nepay69.cc/api/pay/create`，Content-Type: `application/x-www-form-urlencoded`

```go
resp, err := cli.Deposit(go_nepay.NePayMainlandDepositReq{
    OrderId:     "20260806001",   // 唯一订单号（最多50字）
    PayType:     "card_to_card",  // 支付方式（card_to_card / qr_pay / mobile_h5 / ewallet / gateway）
    Amount:      "100.00",        // 支付金额（元，最多两位小数）
    Currency:    "CNY",           // 币别
    UserId:      "user_001",      // 用户编号
    AccountName: "张三",          // 付款人真实姓名（必填）
    // 选填
    ClientIp:    "1.2.3.4",
    ProductName: "商品名称",
    Memo:        "备注",
})
```

**响应字段**：`Status`（1=成功/-1=失败）、`RespCode`（00=成功）、`OrderNo`（系统订单号）、`Url`（跳转地址）

### 代收回调（入金回调）

系统以 POST JSON 推送至 `noticeurl`，处理完成后需回复字符串 `"SUCCESS"`。

```go
// 在 HTTP handler 中，将请求体解析为 NePayMainlandDepositCallbackReq 后调用：
err := cli.DepositCallback(req, func(cb go_nepay.NePayMainlandDepositCallbackReq) error {
    if cb.Status == "1" {
        // 代收成功，处理业务逻辑
    }
    return nil
})
// err != nil 表示验签失败
```

**回调字段**：`Scode`、`OrderId`、`OrderNo`、`Amount`、`Status`（1=成功/-1=失败）、`RespCode`、`RespTime`（UTC ISO8601）、`Sign`

### 代付（出金）

POST `https://nepay69.cc/api/collect/create`，Content-Type: `application/json`

```go
resp, err := cli.Withdraw(go_nepay.NePayMainlandWithdrawReq{
    OrderId:     "20260806002",         // 唯一订单号
    Money:       "1000.00",             // 代付金额（元）
    Currency:    "CNY",                 // 币别
    BankName:    "中国建设银行",         // 银行名称（CNY 必填）
    AccountNo:   "6217001234567890123", // 银行账号
    AccountName: "李四",                // 持卡人真实姓名（必填）
    // 选填
    BranchName: "某支行",
    PayeePhone: "13800138000",
})
```

**响应字段**：`Prc`（1=成功/-1=失败）、`ErrCode`（00=成功）、`Msg`、`OrderNo`（系统订单号）

### 代付回调（出金回调）

系统以 POST JSON 推送至 `notifyurl`，处理完成后需回复字符串 `"SUCCESS"`。

```go
err := cli.WithdrawCallback(req, func(cb go_nepay.NePayMainlandWithdrawCallbackReq) error {
    if cb.Status == "S" {
        // 代付成功，处理业务逻辑
    } else if cb.Status == "F" {
        // 代付失败
    }
    return nil
})
```

**回调字段**：`Scode`、`OrderId`、`OrderNo`、`Money`、`Status`（S=成功/F=失败）、`RespCode`、`RespTime`（UTC ISO8601）、`Sign`

---

## 签名规则（内地版）

使用 **SHA256**（非 MD5），步骤：
1. 移除空值参数，按参数名字母升序排序
2. 参数值进行 URL 编码（hex 必须大写，如 `%3A` 不能是 `%3a`）
3. 末尾拼接 `&hash_key={hash_key}&hash_iv={hash_iv}`
4. SHA256 加密后转大写

---

## 国际版（Client）

面向新疆等地区，使用 MD5 签名。

```go
cli := go_nepay.NewClient(logger, &go_nepay.NePayInitParams{...})
```

支持代收（`Deposit`）、代收回调（`DepositCallback`）、代付（`Withdraw`）、代付回调（`WithdrawCallback`）。
