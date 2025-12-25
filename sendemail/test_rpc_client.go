package main

import (
	"context"
	"log"
	"time"

	pb "email-sender/api"
	"google.golang.org/grpc"
)

func RunTest() {
	// 连接到RPC服务器
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		log.Fatalf("无法连接到RPC服务器: %v", err)
	}
	defer conn.Close()

	// 创建客户端
	client := pb.NewEmailSenderServiceClient(conn)

	// 准备请求数据 - 使用HTML内容和动态数据
	req := &pb.SendEmailRequest{
		SmtpConfig: &pb.SMTPConfig{
			Host:       "smtp.qq.com",
			Port:       465,
			Username:   "your_qq_email@qq.com",
			Password:   "your_qq_email_key",
			FromName:   "测试发送者",
			DailyLimit: 100,
		},
		Subject:     "测试邮件 - RPC发送",
		HtmlContent: "<h1>你好 {{.name}}！</h1><p>欢迎加入{{.company}}。</p>",
		TemplateData: map[string]string{
			"name":    "张三",
			"company": "ABC公司",
		},
		Recipients: []*pb.Recipient{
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

	log.Printf("邮件发送结果: %s", resp.Message)
	log.Printf("成功发送: %d, 发送失败: %d", resp.SentCount, resp.FailedCount)
}