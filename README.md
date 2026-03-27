# Evonet Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/joeluoqiang/evonetsdk.svg)](https://pkg.go.dev/github.com/joeluoqiang/evonetsdk)
[![Go Report Card](https://goreportcard.com/badge/github.com/joeluoqiang/evonetsdk)](https://goreportcard.com/report/github.com/joeluoqiang/evonetsdk)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

Go 语言版本的 Evonet 支付 API SDK，帮助开发者快速集成 Evonet 跨境支付服务。

## 目录

- [功能特性](#功能特性)
- [环境要求](#环境要求)
- [安装](#安装)
- [快速开始](#快速开始)
- [配置选项](#配置选项)
- [API 参考](#api-参考)
  - [Payment API](#payment-api)
  - [Interaction API](#interaction-api)
  - [Event API](#event-api)
  - [Webhook 处理](#webhook-处理)
- [错误处理](#错误处理)
- [类型定义](#类型定义)
- [最佳实践](#最佳实践)
- [常见问题](#常见问题)
- [迁移指南](#迁移指南)
- [贡献指南](#贡献指南)
- [许可证](#许可证)

## 功能特性

- ✅ **完整的 API 支持**
  - Payment API：创建、查询、取消、捕获、退款
  - Interaction API：创建、查询（支持 Drop-in 和 LinkPay）
  - Event API：创建、查询、触发通知

- ✅ **双环境支持**
  - Sandbox 测试环境
  - Production 生产环境

- ✅ **灵活配置**
  - 链式配置选项
  - 自定义 HTTP Client
  - 超时设置

- ✅ **Webhook 支持**
  - 支付通知解析
  - 交互通知解析
  - 通用事件解析

- ✅ **类型安全**
  - 完整的类型定义
  - IDE 自动补全支持
  - 编译时类型检查

## 环境要求

- Go 1.21 或更高版本

## 安装

```bash
go get github.com/joeluoqiang/evonetsdk
```

## 快速开始

### 1. 初始化客户端

```go
package main

import (
    "context"
    "fmt"
    "log"

    evonet "github.com/joeluoqiang/evonetsdk"
)

func main() {
    // 创建客户端
    client, err := evonet.NewClient(
        evonet.WithKeyID("your-key-id"),
        evonet.WithAuthorization("your-authorization"),
        evonet.WithSandbox(), // 生产环境使用 evonet.WithProduction()
    )
    if err != nil {
        log.Fatalf("创建客户端失败: %v", err)
    }

    // 使用客户端...
    fmt.Println("客户端初始化成功")
}
```

### 2. 创建支付（Direct API）

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    evonet "github.com/joeluoqiang/evonetsdk"
    "github.com/joeluoqiang/evonetsdk/models"
    "github.com/joeluoqiang/evonetsdk/payment"
)

func main() {
    client, _ := evonet.NewClient(
        evonet.WithKeyID("your-key-id"),
        evonet.WithAuthorization("your-authorization"),
        evonet.WithProduction(),
    )

    ctx := context.Background()

    // 创建支付
    resp, err := client.Payment.Create(ctx, &payment.CreateRequest{
        MerchantTransID: "order-" + time.Now().Format("20060102150405"),
        Amount: models.Amount{
            Currency: string(models.CurrencyJPY),
            Value:    1000.00,
        },
        PaymentMethod: models.PaymentMethod{
            Type: models.PaymentMethodCard,
            Card: &models.CardInfo{
                Number:     "4111111111111111",
                ExpMonth:   "12",
                ExpYear:    "2025",
                CVV:        "123",
                HolderName: "Test User",
            },
        },
        WebhookURL: "https://your-server.com/webhook",
    })
    if err != nil {
        log.Fatalf("创建支付失败: %v", err)
    }

    fmt.Printf("支付ID: %s\n", resp.PaymentID)
    fmt.Printf("状态: %s\n", resp.Status)
}
```

### 3. 创建交互（Drop-in / LinkPay）

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    evonet "github.com/joeluoqiang/evonetsdk"
    "github.com/joeluoqiang/evonetsdk/interaction"
    "github.com/joeluoqiang/evonetsdk/models"
)

func main() {
    client, _ := evonet.NewClient(
        evonet.WithKeyID("your-key-id"),
        evonet.WithAuthorization("your-authorization"),
        evonet.WithSandbox(),
    )

    ctx := context.Background()
    orderTime := time.Now()

    // 创建交互（Drop-in 支付页面）
    resp, err := client.Interaction.Create(ctx, &interaction.CreateRequest{
        MerchantOrderID: "order-" + orderTime.Format("20060102150405"),
        OrderInfo: models.OrderInfo{
            MerchantOrderID:   "order-" + orderTime.Format("20060102150405"),
            MerchantOrderTime: orderTime,
            OrderAmount: models.Amount{
                Currency: string(models.CurrencyJPY),
                Value:    1000.00,
            },
        },
        PaymentMethod: &interaction.PaymentMethodConfig{
            EnabledPaymentMethods: []models.PaymentMethodType{
                models.PaymentMethodCard,
                models.PaymentMethodAlipay,
                models.PaymentMethodWeChatPay,
            },
        },
        ValidTime:  60, // 有效期 60 分钟
        WebhookURL: "https://your-server.com/webhook",
    })
    if err != nil {
        log.Fatalf("创建交互失败: %v", err)
    }

    // 将 DropinURL 返回给前端，引导用户完成支付
    fmt.Printf("交互ID: %s\n", resp.InteractionID)
    fmt.Printf("Drop-in URL: %s\n", resp.DropinURL)
}
```

## 配置选项

### 基础配置

```go
client, err := evonet.NewClient(
    // 必填：API 密钥
    evonet.WithKeyID("your-key-id"),
    evonet.WithAuthorization("your-authorization"),

    // 环境（二选一）
    evonet.WithSandbox(),      // 测试环境
    evonet.WithProduction(),   // 生产环境

    // 可选：自定义 Base URL
    evonet.WithBaseURL("https://custom-api.example.com"),
)
```

### 高级配置

```go
import (
    "net/http"
    "time"
)

// 自定义超时
client, err := evonet.NewClient(
    evonet.WithKeyID("your-key-id"),
    evonet.WithAuthorization("your-authorization"),
    evonet.WithProduction(),
    evonet.WithTimeout(60 * time.Second), // 默认 30 秒
)

// 自定义 HTTP Client
customHTTPClient := &http.Client{
    Timeout: 60 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}

client, err := evonet.NewClient(
    evonet.WithKeyID("your-key-id"),
    evonet.WithAuthorization("your-authorization"),
    evonet.WithProduction(),
    evonet.WithHTTPClient(customHTTPClient),
)
```

### 配置选项列表

| 选项 | 说明 | 默认值 |
|------|------|--------|
| `WithKeyID(keyID string)` | API 密钥 ID | *必填* |
| `WithAuthorization(auth string)` | 授权令牌 | *必填* |
| `WithSandbox()` | 使用测试环境 | - |
| `WithProduction()` | 使用生产环境 | - |
| `WithBaseURL(url string)` | 自定义 API 地址 | `https://sandbox.evonetonline.com` |
| `WithTimeout(d time.Duration)` | 请求超时时间 | `30s` |
| `WithHTTPClient(client *http.Client)` | 自定义 HTTP 客户端 | 默认客户端 |

## API 参考

### Payment API

支付 API 用于直接处理支付请求。

#### 创建支付

```go
resp, err := client.Payment.Create(ctx, &payment.CreateRequest{
    MerchantTransID: "unique-trans-id",  // 商户交易ID，必须唯一
    Amount: models.Amount{
        Currency: string(models.CurrencyJPY),
        Value:    1000.00,
    },
    PaymentMethod: models.PaymentMethod{
        Type: models.PaymentMethodCard,
        Card: &models.CardInfo{
            Number:     "4111111111111111",
            ExpMonth:   "12",
            ExpYear:    "2025",
            CVV:        "123",
            HolderName: "Card Holder",
        },
    },
    CustomerInfo: &models.CustomerInfo{
        Name:  "John Doe",
        Email: "john@example.com",
        Phone: "+819012345678",
    },
    WebhookURL:  "https://your-server.com/webhook",
    Description: "Order #12345",
    Metadata: map[string]string{
        "order_id": "12345",
        "user_id":  "user-abc",
    },
})
```

#### 查询支付

```go
resp, err := client.Payment.Get(ctx, "merchant-trans-id")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("状态: %s\n", resp.Status)
fmt.Printf("金额: %.2f %s\n", resp.Amount.Value, resp.Amount.Currency)

if resp.RefundedAmount != nil {
    fmt.Printf("已退款: %.2f %s\n", resp.RefundedAmount.Value, resp.RefundedAmount.Currency)
}
```

#### 取消支付

```go
resp, err := client.Payment.Cancel(ctx, "merchant-trans-id")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("取消成功，状态: %s\n", resp.Status)
```

#### 捕获支付

```go
// 全额捕获
resp, err := client.Payment.Capture(ctx, "merchant-trans-id", nil)

// 部分捕获
resp, err := client.Payment.Capture(ctx, "merchant-trans-id", &payment.CaptureRequest{
    Amount: &models.Amount{
        Currency: string(models.CurrencyJPY),
        Value:    500.00, // 只捕获部分金额
    },
})
```

#### 退款

```go
// 全额退款
resp, err := client.Payment.Refund(ctx, "merchant-trans-id", &payment.RefundRequest{
    RefundAmount: models.Amount{
        Currency: string(models.CurrencyJPY),
        Value:    1000.00,
    },
    Reason: "Customer request",
})

// 部分退款
resp, err := client.Payment.Refund(ctx, "merchant-trans-id", &payment.RefundRequest{
    RefundAmount: models.Amount{
        Currency: string(models.CurrencyJPY),
        Value:    500.00,
    },
    Reason: "Partial refund",
})

fmt.Printf("退款ID: %s\n", resp.RefundID)
```

### Interaction API

交互 API 用于创建 Drop-in 支付页面或 LinkPay 支付链接。

#### 创建交互

```go
resp, err := client.Interaction.Create(ctx, &interaction.CreateRequest{
    MerchantOrderID: "order-123",
    OrderInfo: models.OrderInfo{
        MerchantOrderID:   "order-123",
        MerchantOrderTime: time.Now(),
        MerchantOrderReference: "REF-123", // 可选
        OrderAmount: models.Amount{
            Currency: string(models.CurrencyJPY),
            Value:    1000.00,
        },
    },
    PaymentMethod: &interaction.PaymentMethodConfig{
        EnabledPaymentMethods: []models.PaymentMethodType{
            models.PaymentMethodCard,
            models.PaymentMethodAlipay,
            models.PaymentMethodWeChatPay,
            models.PaymentMethodLinePay,
        },
        DefaultPaymentMethod: models.PaymentMethodCard,
    },
    WebhookURL: "https://your-server.com/webhook",
    ValidTime:  60, // 有效期（分钟），范围 5-43200
    CustomerInfo: &models.CustomerInfo{
        Name:  "John Doe",
        Email: "john@example.com",
    },
    CollectCustomerInfo: &interaction.CollectCustomerInfo{
        Name:           true,
        Email:          true,
        Phone:          true,
        BillingAddress: false,
        ShippingAddress: true,
    },
})

// Drop-in 模式：将 URL 返回给前端
fmt.Printf("Drop-in URL: %s\n", resp.DropinURL)

// LinkPay 模式：发送链接给客户
fmt.Printf("LinkPay URL: %s\n", resp.LinkPayURL)

// QR 码支付模式
fmt.Printf("QR Code URL: %s\n", resp.QRCodeURL)
```

#### 查询交互

```go
resp, err := client.Interaction.Get(ctx, "merchant-order-id")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("状态: %s\n", resp.Status)

if resp.PaymentInfo != nil {
    fmt.Printf("支付ID: %s\n", resp.PaymentInfo.PaymentID)
    fmt.Printf("支付状态: %s\n", resp.PaymentInfo.Status)
}
```

### Event API

事件 API 用于触发或查询事件通知。

#### 创建事件（触发通知）

```go
resp, err := client.Event.Create(ctx, &event.CreateRequest{
    EventCode:       "LinkPay",
    MerchantOrderID: "order-123",
})

fmt.Printf("事件ID: %s\n", resp.EVOEventID)
```

#### 查询事件

```go
resp, err := client.Event.Get(ctx, "evo-event-id")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("事件类型: %s\n", resp.EventCode)
fmt.Printf("事件状态: %s\n", resp.Status)
```

#### 触发事件通知

```go
resp, err := client.Event.Trigger(ctx, "evo-event-id")
```

### Webhook 处理

SDK 提供了 Webhook 处理器来解析来自 Evonet 的通知。

#### HTTP Handler 示例

```go
package main

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"

    evonet "github.com/joeluoqiang/evonetsdk"
)

var webhookHandler = evonet.NewWebhookHandler()

func handleWebhook(w http.ResponseWriter, r *http.Request) {
    // 1. 解析通用事件
    event, err := webhookHandler.Parse(r)
    if err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    // 2. 根据事件类型处理
    switch event.EventCode {
    case "payment":
        handlePaymentWebhook(r)
    case "interaction":
        handleInteractionWebhook(r)
    default:
        fmt.Printf("未知事件类型: %s\n", event.EventCode)
    }

    // 3. 返回成功响应
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handlePaymentWebhook(r *http.Request) {
    event, err := webhookHandler.ParsePayment(r)
    if err != nil {
        fmt.Printf("解析支付webhook失败: %v\n", err)
        return
    }

    fmt.Printf("支付通知:\n")
    fmt.Printf("  交易ID: %s\n", event.MerchantTransID)
    fmt.Printf("  支付ID: %s\n", event.PaymentID)
    fmt.Printf("  状态: %s\n", event.Status)
    fmt.Printf("  金额: %.2f %s\n", event.Amount.Value, event.Amount.Currency)
    fmt.Printf("  结果码: %s\n", event.Result.Code)

    // 根据状态更新订单
    switch event.Status {
    case models.PaymentStatusSuccess:
        // 支付成功，更新订单状态
        fmt.Println("支付成功！")
    case models.PaymentStatusFailed:
        // 支付失败，记录日志
        fmt.Printf("支付失败: %s\n", event.Result.Message)
    case models.PaymentStatusRefunded:
        // 退款成功
        fmt.Println("退款成功！")
    }
}

func handleInteractionWebhook(r *http.Request) {
    event, err := webhookHandler.ParseInteraction(r)
    if err != nil {
        fmt.Printf("解析交互webhook失败: %v\n", err)
        return
    }

    fmt.Printf("交互通知:\n")
    fmt.Printf("  订单ID: %s\n", event.MerchantOrderID)
    fmt.Printf("  交互ID: %s\n", event.InteractionID)
    fmt.Printf("  状态: %s\n", event.Status)

    // 如果包含支付信息
    if event.PaymentInfo != nil {
        fmt.Printf("  支付ID: %s\n", event.PaymentInfo.PaymentID)
    }
}

func main() {
    http.HandleFunc("/webhook", handleWebhook)
    fmt.Println("Webhook 服务启动在 :8080")
    http.ListenAndServe(":8080", nil)
}
```

#### Gin 框架示例

```go
package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
    evonet "github.com/joeluoqiang/evonetsdk"
)

var webhookHandler = evonet.NewWebhookHandler()

func webhookHandler(c *gin.Context) {
    event, err := webhookHandler.ParsePayment(c.Request)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }

    // 处理支付通知
    // ...

    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func main() {
    r := gin.Default()
    r.POST("/webhook", webhookHandler)
    r.Run(":8080")
}
```

## 错误处理

### 错误类型

SDK 使用统一的 `APIError` 类型表示 API 错误：

```go
type APIError struct {
    Code       string // 错误码
    Message    string // 错误信息
    HTTPStatus int    // HTTP 状态码
}
```

### 错误处理示例

```go
import (
    "errors"
    "fmt"

    evonet "github.com/joeluoqiang/evonetsdk"
)

resp, err := client.Payment.Create(ctx, req)
if err != nil {
    var apiErr *evonet.APIError
    if errors.As(err, &apiErr) {
        // API 错误
        fmt.Printf("API错误: %s - %s (HTTP %d)\n",
            apiErr.Code,
            apiErr.Message,
            apiErr.HTTPStatus)

        // 根据错误码处理
        switch apiErr.Code {
        case "AUTH001":
            fmt.Println("认证失败，请检查API密钥")
        case "RATE001":
            fmt.Println("请求频率超限，请稍后重试")
        case "VALID001":
            fmt.Println("请求参数无效")
        default:
            fmt.Printf("业务错误: %s\n", apiErr.Message)
        }
    } else {
        // 网络或其他错误
        fmt.Printf("请求失败: %v\n", err)
    }
    return
}
```

### 常见错误码

| 错误码 | 说明 | 处理建议 |
|--------|------|----------|
| `AUTH001` | 认证失败 | 检查 KeyID 和 Authorization 是否正确 |
| `RATE001` | 请求频率超限 | 实现重试逻辑，使用指数退避 |
| `VALID001` | 请求参数无效 | 检查请求参数格式 |
| `PAY001` | 支付不存在 | 检查 MerchantTransID 是否正确 |
| `INT001` | 交互不存在 | 检查 MerchantOrderID 是否正确 |

## 类型定义

### 支付状态 (PaymentStatus)

```go
const (
    PaymentStatusCreated          PaymentStatus = "created"
    PaymentStatusPending          PaymentStatus = "pending"
    PaymentStatusSuccess          PaymentStatus = "success"
    PaymentStatusFailed           PaymentStatus = "failed"
    PaymentStatusCancelled        PaymentStatus = "cancelled"
    PaymentStatusRefunded         PaymentStatus = "refunded"
    PaymentStatusPartiallyRefunded PaymentStatus = "partially_refunded"
)
```

### 支付方式类型 (PaymentMethodType)

```go
const (
    PaymentMethodCard        PaymentMethodType = "card"
    PaymentMethodAlipay      PaymentMethodType = "alipay"
    PaymentMethodWeChatPay   PaymentMethodType = "wechatpay"
    PaymentMethodLinePay     PaymentMethodType = "linepay"
    PaymentMethodGrabPay     PaymentMethodType = "grabpay"
    PaymentMethodPayPay      PaymentMethodType = "paypay"
    PaymentMethodMerpay      PaymentMethodType = "merpay"
    PaymentMethodRakutenPay  PaymentMethodType = "rakutenpay"
    PaymentMethodAuPay       PaymentMethodType = "aupay"
    PaymentMethodDBarai      PaymentMethodType = "dbarai"
    PaymentMethodKonbini     PaymentMethodType = "konbini"
    PaymentMethodBankTransfer PaymentMethodType = "banktransfer"
)
```

### 货币类型 (Currency)

```go
const (
    CurrencyJPY Currency = "JPY"  // 日元
    CurrencyCNY Currency = "CNY"  // 人民币
    CurrencyHKD Currency = "HKD"  // 港币
    CurrencyUSD Currency = "USD"  // 美元
    CurrencySGD Currency = "SGD"  // 新加坡元
    CurrencyKRW Currency = "KRW"  // 韩元
    CurrencyTWD Currency = "TWD"  // 新台币
    CurrencyTHB Currency = "THB"  // 泰铢
    CurrencyMYR Currency = "MYR"  // 马来西亚林吉特
    CurrencyPHP Currency = "PHP"  // 菲律宾比索
    CurrencyIDR Currency = "IDR"  // 印尼盾
    CurrencyVND Currency = "VND"  // 越南盾
)
```

### 交互状态 (InteractionStatus)

```go
const (
    InteractionStatusPending    InteractionStatus = "pending"
    InteractionStatusProcessing InteractionStatus = "processing"
    InteractionStatusSuccess    InteractionStatus = "success"
    InteractionStatusFailed     InteractionStatus = "failed"
    InteractionStatusExpired    InteractionStatus = "expired"
    InteractionStatusCancelled  InteractionStatus = "cancelled"
)
```

## 最佳实践

### 1. 幂等性处理

为每个交易生成唯一的 MerchantTransID，避免重复扣款：

```go
import (
    "crypto/rand"
    "encoding/hex"
    "time"
)

func generateTransID() string {
    b := make([]byte, 4)
    rand.Read(b)
    return time.Now().Format("20060102150405") + hex.EncodeToString(b)
}

transID := generateTransID()
```

### 2. 错误重试

对于网络错误和限流错误，实现重试逻辑：

```go
import (
    "context"
    "time"

    evonet "github.com/joeluoqiang/evonetsdk"
)

func createPaymentWithRetry(client *evonet.Client, ctx context.Context, req *payment.CreateRequest) (*payment.CreateResponse, error) {
    var resp *payment.CreateResponse
    var err error

    maxRetries := 3
    for i := 0; i < maxRetries; i++ {
        resp, err = client.Payment.Create(ctx, req)
        if err == nil {
            return resp, nil
        }

        var apiErr *evonet.APIError
        if errors.As(err, &apiErr) {
            // 不重试认证错误
            if apiErr.Code == "AUTH001" {
                return nil, err
            }
        }

        // 指数退避
        time.Sleep(time.Duration(i+1) * time.Second)
    }

    return nil, err
}
```

### 3. 上下文超时控制

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

resp, err := client.Payment.Create(ctx, req)
```

### 4. 安全存储凭据

不要在代码中硬编码凭据，使用环境变量：

```go
import "os"

client, err := evonet.NewClient(
    evonet.WithKeyID(os.Getenv("EVONET_KEY_ID")),
    evonet.WithAuthorization(os.Getenv("EVONET_AUTHORIZATION")),
    evonet.WithProduction(),
)
```

### 5. 日志记录

记录关键操作，便于排查问题：

```go
import "log"

resp, err := client.Payment.Create(ctx, req)
if err != nil {
    log.Printf("创建支付失败: transID=%s, error=%v", req.MerchantTransID, err)
    return err
}

log.Printf("创建支付成功: transID=%s, paymentID=%s, status=%s",
    req.MerchantTransID,
    resp.PaymentID,
    resp.Status)
```

### 6. Webhook 验证

确保 Webhook 端点使用 HTTPS，并验证请求来源：

```go
func handleWebhook(w http.ResponseWriter, r *http.Request) {
    // 检查请求方法
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    // 检查 Content-Type
    if r.Header.Get("Content-Type") != "application/json" {
        http.Error(w, "Invalid content type", http.StatusBadRequest)
        return
    }

    // 处理 webhook...
}
```

## 常见问题

### Q: Sandbox 和 Production 环境的区别？

| 环境 | Base URL | 用途 |
|------|----------|------|
| Sandbox | `https://sandbox.evonetonline.com` | 开发测试，使用测试卡号 |
| Production | `https://api.evonetonline.com` | 生产环境，真实交易 |

### Q: 如何获取 API 密钥？

1. 登录 Evonet 商户后台
2. 进入「设置」→「API 配置」
3. 创建或查看 API 密钥（KeyID 和 Authorization）

### Q: 支持哪些支付方式？

SDK 支持多种亚洲主流支付方式：

- **信用卡/借记卡**：Visa、Mastercard、JCB、银联等
- **电子钱包**：支付宝、微信支付、LINE Pay、GrabPay、PayPay、Merpay 等
- **便利店支付**：7-11、全家、罗森等（日本）
- **银行转账**

### Q: 如何测试支付流程？

Sandbox 环境提供测试卡号：

```
Visa:       4111111111111111
Mastercard: 5555555555554444
JCB:        3530111333300000
```

### Q: Webhook 没收到通知怎么办？

1. 确保 Webhook URL 可公网访问
2. 检查服务器防火墙设置
3. 确认使用 HTTPS 协议
4. 查看 Evonet 商户后台的通知日志

### Q: 如何处理部分退款？

多次调用 Refund 接口，每次指定退款金额：

```go
// 第一次退款 300
client.Payment.Refund(ctx, transID, &payment.RefundRequest{
    RefundAmount: models.Amount{Currency: "JPY", Value: 300},
    Reason: "Partial refund 1",
})

// 第二次退款 200
client.Payment.Refund(ctx, transID, &payment.RefundRequest{
    RefundAmount: models.Amount{Currency: "JPY", Value: 200},
    Reason: "Partial refund 2",
})
```

## 迁移指南

### 从旧版本迁移

如果从其他版本迁移，请注意以下变更：

1. **包导入路径变更**
   ```go
   // 旧版本
   import "github.com/oldorg/evonet"

   // 新版本
   import evonet "github.com/joeluoqiang/evonetsdk"
   ```

2. **客户端初始化变更**
   ```go
   // 旧版本
   client := evonet.NewClient("key-id", "auth")

   // 新版本
   client, _ := evonet.NewClient(
       evonet.WithKeyID("key-id"),
       evonet.WithAuthorization("auth"),
   )
   ```

## 贡献指南

欢迎提交 Issue 和 Pull Request！

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

### 开发环境设置

```bash
# 克隆仓库
git clone https://github.com/joeluoqiang/evonetsdk.git
cd evonet-go

# 安装依赖
go mod download

# 运行测试
go test ./...

# 运行示例
go run example/main.go
```

## 许可证

本项目采用 MIT 许可证。详见 [LICENSE](LICENSE) 文件。

---

## 联系方式

- **文档**: [https://developer.evonetonline.com](https://developer.evonetonline.com)
- **问题反馈**: [GitHub Issues](https://github.com/joeluoqiang/evonetsdk/issues)
- **技术支持**: support@evonetonline.com

---

*最后更新: 2026-03-27*