# SDK 使用说明

## 简介

SDK (Software Development Kit) 提供了一种简便的方式来从外部系统调用邮件发送服务。

## 安装

```bash
go get email-sender/sdk
```

## 快速开始

### 创建客户端

```go
client, err := sdk.NewEmailSenderClient("localhost:50051")
if err != nil {
    log.Fatal(err)
}
defer client.Close()
```

### 发送邮件

```go
req := &sdk.SendEmailRequest{
    SMTPConfig: sdk.SMTPConfig{
        Host:       "smtp.qq.com",
        Port:       465,
        Username:   "your_qq_email@qq.com",
        Password:   "your_qq_email_key",
        FromName:   "测试发送者",
        DailyLimit: 100,
    },
    Subject:    "测试邮件",
    TemplateID: "1",
    TemplateData: map[string]string{
        "Name": "张三",
        "Info": "测试信息",
    },
    Recipients: []sdk.Recipient{
        {
            Name:  "张三",
            Email: "recipient@example.com",
        },
    },
}

ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

resp, err := client.SendEmail(ctx, req)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("发送结果: %s\n", resp.Message)
```

## API 文档

### `NewEmailSenderClient`

创建一个新的邮件发送客户端。

```go
func NewEmailSenderClient(address string) (*EmailSenderClient, error)
```

### `EmailSenderClient.SendEmail`

发送邮件。

```go
func (c *EmailSenderClient) SendEmail(ctx context.Context, req *SendEmailRequest) (*SendEmailResponse, error)
```

### `EmailSenderClient.Close`

关闭客户端连接。

```go
func (c *EmailSenderClient) Close() error
```

## 数据结构

### `SendEmailRequest`

发送邮件请求结构。

| 字段 | 类型 | 描述 |
|------|------|------|
| SMTPConfig | SMTPConfig | SMTP配置 |
| Subject | string | 邮件主题 |
| HTMLContent | string | HTML内容（与TemplateID二选一） |
| TemplateID | string | 模板ID（与HTMLContent二选一） |
| TemplateData | map[string]string | 模板数据 |
| Recipients | []Recipient | 收件人列表 |

### `SMTPConfig`

SMTP配置。

| 字段 | 类型 | 描述 |
|------|------|------|
| Host | string | SMTP服务器地址 |
| Port | int | SMTP端口 |
| Username | string | 用户名 |
| Password | string | 密码 |
| FromName | string | 发件人名称 |
| DailyLimit | int | 每日发送限制 |

### `Recipient`

收件人信息。

| 字段 | 类型 | 描述 |
|------|------|------|
| Name | string | 收件人姓名 |
| Email | string | 收件人邮箱 |
| Info | string | 额外信息 |

### `SendEmailResponse`

发送邮件响应。

| 字段 | 类型 | 描述 |
|------|------|------|
| Success | bool | 是否成功 |
| Message | string | 响应消息 |
| SentCount | int | 成功发送数量 |
| FailedCount | int | 发送失败数量 |