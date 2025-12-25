// sdk/example_test.go
package sdk_test

import (
	"context"
	"fmt"
	"log"
	"time"

	"email-sender/sdk"
)

func ExampleClient_SendEmail() {
	// 创建客户端
	client, err := sdk.NewEmailSenderClient("localhost:50051")
	if err != nil {
		log.Fatalf("无法创建客户端: %v", err)
	}
	defer client.Close()

	// 准备请求数据
	req := &sdk.SendEmailRequest{
		SMTPConfig: sdk.SMTPConfig{
			Host:       "smtp.qq.com",
			Port:       465,
			Username:   "your_qq_email@qq.com",
			Password:   "your_qq_email_key",
			FromName:   "测试发送者",
			DailyLimit: 100,
		},
		Subject:    "测试邮件 - SDK发送",
		TemplateID: "1", // 使用默认模板
		TemplateData: map[string]string{
			"Name": "张三",
			"Info": "这是通过SDK发送的测试邮件",
		},
		Recipients: []sdk.Recipient{
			{
				Name:  "张三",
				Email: "recipient@example.com",
			},
		},
	}

	// 设置超时
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 发送邮件
	resp, err := client.SendEmail(ctx, req)
	if err != nil {
		log.Fatalf("发送邮件失败: %v", err)
	}

	fmt.Printf("邮件发送结果: %s\n", resp.Message)
	fmt.Printf("成功发送: %d, 发送失败: %d\n", resp.SentCount, resp.FailedCount)

	// Output:
	// 邮件发送结果: Email sending completed. Sent: 1, Failed: 0
	// 成功发送: 1, 发送失败: 0
}