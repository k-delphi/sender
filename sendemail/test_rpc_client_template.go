package main

import (
	"context"
	"log"
	"time"

	pb "email-sender/api"
	"google.golang.org/grpc"
)

func mainTest() {
	// 连接到RPC服务器
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		log.Fatalf("无法连接到RPC服务器: %v", err)
	}
	defer conn.Close()

	// 创建客户端
	client := pb.NewEmailSenderServiceClient(conn)

	// 准备请求数据 - 使用模板
	req := &pb.SendEmailRequest{
		SmtpConfig: &pb.SMTPConfig{
			Host:       "smtp.qq.com",
			Port:       465,
			Username:   "your_qq_email@qq.com",
			Password:   "your_qq_email_key",
			FromName:   "测试发送者",
			DailyLimit: 100,
		},
		Subject:    "测试邮件 - RPC发送模板",
		TemplateId: "1", // 使用默认模板
		TemplateData: map[string]string{
			"Name": "李四",
			"Info": "这是通过模板发送的测试邮件",
		},
		Recipients: []*pb.Recipient{
			{
				Name:  "李四",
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