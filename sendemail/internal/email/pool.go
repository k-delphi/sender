// internal/email/pool.go
package email

import (
	"email-sender/internal/excel"
	"email-sender/internal/worker"
	"fmt"
	"html/template"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/spf13/viper"
)

type SenderPool struct {
	senders []*Sender
	current int
	mu      sync.Mutex
}

func NewSenderPool() (*SenderPool, error) {
	var configs []SMTPConfig
	if err := viper.UnmarshalKey("smtp.servers", &configs); err != nil {
		return nil, fmt.Errorf("解析SMTP配置失败: %w", err)
	}

	if len(configs) == 0 {
		return nil, fmt.Errorf("没有配置SMTP服务器")
	}

	var senders []*Sender
	for _, config := range configs {
		senders = append(senders, NewSender(config))
	}

	return &SenderPool{
		senders: senders,
		current: 0,
	}, nil
}

func (sp *SenderPool) GetAvailableSender() *Sender {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	// 轮询找到可用的发送器
	for i := 0; i < len(sp.senders); i++ {
		sender := sp.senders[sp.current]
		sp.current = (sp.current + 1) % len(sp.senders)

		if sender.CanSend() {
			return sender
		}
	}

	return nil // 所有发送器都已达到限制
}

// 添加关闭所有连接的方法
func (sp *SenderPool) Close() {
	for _, sender := range sp.senders {
		sender.Close()
	}
}

func (sp *SenderPool) SendBatch(workerPool *worker.Pool, recipients []excel.Recipient, templatePath string) error {
	// 确保在函数结束时关闭所有连接
	defer sp.Close()

	// 加载邮件模板
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return fmt.Errorf("解析邮件模板失败: %w", err)
	}

	subject := viper.GetString("email.subject")
	batchSize := viper.GetInt("worker.batch_size")
	delay := time.Duration(viper.GetInt("worker.delay_seconds")) * time.Second

	var wg sync.WaitGroup
	successCount := 0
	failureCount := 0
	var mu sync.Mutex

	// 分批处理
	for i := 0; i < len(recipients); i += batchSize {
		end := i + batchSize
		if end > len(recipients) {
			end = len(recipients)
		}

		batch := recipients[i:end]

		for _, recipient := range batch {
			wg.Add(1)

			task := func(r excel.Recipient) func() {
				return func() {
					defer wg.Done()

					sender := sp.GetAvailableSender()
					if sender == nil {
						log.Printf("警告: 所有邮箱都已达到发送限制，跳过 %s", r.Email)
						mu.Lock()
						failureCount++
						mu.Unlock()
						return
					}

					// 渲染邮件内容
					var body strings.Builder
					data := map[string]interface{}{
						"Name": r.Name,
						"Info": r.Info,
					}

					if err := tmpl.Execute(&body, data); err != nil {
						log.Printf("渲染邮件模板失败 %s: %v", r.Email, err)
						mu.Lock()
						failureCount++
						mu.Unlock()
						return
					}

					// 重试机制
					retryTimes := viper.GetInt("worker.retry_times")
					var lastErr error

					for attempt := 0; attempt <= retryTimes; attempt++ {
						if attempt > 0 {
							time.Sleep(time.Duration(attempt) * time.Second)
							log.Printf("重试发送邮件给 %s (第%d次)", r.Email, attempt)
						}
						if err := sender.SendEmail(r.Email, subject, body.String(), "", "text/html"); err != nil {

							lastErr = err
							continue
						}

						mu.Lock()
						successCount++
						mu.Unlock()
						return
					}

					log.Printf("发送邮件失败 %s: %v", r.Email, lastErr)
					mu.Lock()
					failureCount++
					mu.Unlock()
				}
			}(recipient)

			workerPool.Submit(task)
		}

		// 批次间延迟
		if i+batchSize < len(recipients) {
			time.Sleep(delay)
		}
	}

	wg.Wait()

	log.Printf("邮件发送完成! 成功: %d, 失败: %d, 总计: %d",
		successCount, failureCount, len(recipients))

	return nil
}
