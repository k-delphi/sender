// internal/rpc/server.go
package rpc

import (
	"context"
	pb "email-sender/api"
	"email-sender/internal/email"
	"email-sender/internal/excel"
	tmpl "email-sender/internal/template"
	"email-sender/internal/worker"
	"fmt"

	"strings"
	"sync"
)

type EmailSenderServer struct {
	pb.UnimplementedEmailSenderServiceServer
}

func NewEmailSenderServer() *EmailSenderServer {
	return &EmailSenderServer{}
}

func (s *EmailSenderServer) SendEmail(ctx context.Context, req *pb.SendEmailRequest) (*pb.SendEmailResponse, error) {
	// 转换SMTP配置
	config := email.SMTPConfig{
		Host:       req.SmtpConfig.Host,
		Port:       int(req.SmtpConfig.Port),
		Username:   req.SmtpConfig.Username,
		Password:   req.SmtpConfig.Password,
		FromName:   req.SmtpConfig.FromName,
		DailyLimit: int(req.SmtpConfig.DailyLimit),
	}

	// 创建发送器
	sender := email.NewSender(config)
	defer sender.Close()

	// 创建工作者池
	workerPool := worker.NewPool(3)
	defer workerPool.Close()

	// 转换收件人
	var recipients []excel.Recipient
	for _, r := range req.Recipients {
		recipients = append(recipients, excel.Recipient{
			Name:  r.Name,
			Email: r.Email,
			Info:  r.Info,
		})
	}

	// 发送邮件
	successCount := 0
	failureCount := 0
	var mu sync.Mutex

	var wg sync.WaitGroup
	for _, recipient := range recipients {
		wg.Add(1)

		task := func(r excel.Recipient) func() {
			return func() {
				defer wg.Done()

				var body string

				// 如果提供了template_id，使用模板系统
				if req.TemplateId != "" {
					// 获取模板管理器
					tmplManager := tmpl.GetTemplateManager()

					// 获取模板
					t, err := tmplManager.GetTemplate(req.TemplateId)
					if err != nil {
						mu.Lock()
						failureCount++
						mu.Unlock()
						return
					}

					// 准备模板数据
					data := map[string]interface{}{
						"Name": r.Name,
						"Info": r.Info,
					}

					// 合并模板数据
					for k, v := range req.TemplateData {
						data[k] = v
					}

					// 渲染模板
					var buf strings.Builder
					if err := t.Execute(&buf, data); err != nil {
						mu.Lock()
						failureCount++
						mu.Unlock()
						return
					}
					body = buf.String()
				} else {
					// 否则使用HTML内容，并处理动态数据替换
					body = req.HtmlContent
					// 处理模板数据替换
					for key, value := range req.TemplateData {
						placeholder := fmt.Sprintf("{{.%s}}", key)
						body = strings.ReplaceAll(body, placeholder, value)
					}
				}

				if err := sender.SendEmail(r.Email, req.Subject, body, config.FromName, config.Username); err != nil {
					mu.Lock()
					failureCount++
					mu.Unlock()
				} else {
					mu.Lock()
					successCount++
					mu.Unlock()
				}
			}
		}(recipient)

		workerPool.Submit(task)
	}

	wg.Wait()

	return &pb.SendEmailResponse{
		Success:     true,
		Message:     fmt.Sprintf("Email sending completed. Sent: %d, Failed: %d", successCount, failureCount),
		SentCount:   int32(successCount),
		FailedCount: int32(failureCount),
	}, nil
}
