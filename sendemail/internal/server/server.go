// internal/server/server.go
package server

import (
	"email-sender/internal/email"
	"email-sender/internal/excel"
	tmpl "email-sender/internal/template"
	"email-sender/internal/worker"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/spf13/viper"
)

type Server struct {
	port string
}

type DefaultEmailRequest struct {
	From struct {
		Email string `json:"email"`
		Name  string `json:"name,omitempty"`
	} `json:"from"`
	To []struct {
		Email string `json:"email"`
		Name  string `json:"name,omitempty"`
	} `json:"to"`
	Subject string `json:"subject"`
	Content struct {
		Html    string `json:"html,omitempty"`
		Text    string `json:"text,omitempty"`
		ReplyTo *struct {
			Email string `json:"email"`
			Name  string `json:"name,omitempty"`
		} `json:"reply_to,omitempty"`
		TemplateID   string                 `json:"template_id,omitempty"`
		DynamicData  map[string]interface{} `json:"dynamic_data,omitempty"`
		Attachments  []Attachment           `json:"attachments,omitempty"`
		InlineImages []InlineImage          `json:"inline_images,omitempty"`
	} `json:"content"`
	Time               string `json:"time,omitempty"`
	QQEmailAccount     string `json:"qq_email_account,omitempty"`
	QQEmailKey         string `json:"qq_email_key,omitempty"`
	GmailEmailAccount  string `json:"gmail_email_account,omitempty"`
	GmailEmailPassword string `json:"gmail_email_password,omitempty"`
}

type CustomEmailRequest struct {
	From struct {
		Email string `json:"email"`
		Name  string `json:"name,omitempty"`
	} `json:"from"`
	To []struct {
		Email string `json:"email"`
		Name  string `json:"name,omitempty"`
	} `json:"to"`
	Subject string `json:"subject"`
	Content struct {
		Html         string        `json:"html,omitempty"`
		Text         string        `json:"text,omitempty"`
		ReplyTo      *ReplyTo      `json:"reply_to,omitempty"`
		Attachments  []Attachment  `json:"attachments,omitempty"`
		InlineImages []InlineImage `json:"inline_images,omitempty"`
	} `json:"content"`
	QQEmailAccount     string `json:"qq_email_account,omitempty"`
	QQEmailKey         string `json:"qq_email_key,omitempty"`
	GmailEmailAccount  string `json:"gmail_email_account,omitempty"`
	GmailEmailPassword string `json:"gmail_email_password,omitempty"`
	Time               string `json:"time,omitempty"`
}

type ReplyTo struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type Attachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Content     string `json:"content"`
	URL         string `json:"url,omitempty"`
}

type InlineImage struct {
	CID         string `json:"cid"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Content     string `json:"content"`
	URL         string `json:"url,omitempty"`
}

func NewServer(port string) *Server {
	return &Server{port: port}
}

func (s *Server) Start() error {
	http.HandleFunc("/sendDefaultEmail", s.handleSendDefaultEmail)

	log.Printf("服务器启动在端口 %s", s.port)
	return http.ListenAndServe(":"+s.port, nil)
}

func (s *Server) handleSendDefaultEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "只支持POST方法", http.StatusMethodNotAllowed)
		return
	}

	// 验证认证头
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		http.Error(w, "缺少或无效的Authorization头", http.StatusUnauthorized)
		return
	}

	// 验证内容类型
	contentType := r.Header.Get("Content-Type")
	if contentType != "application/json" {
		http.Error(w, "Content-Type必须为application/json", http.StatusBadRequest)
		return
	}

	var req DefaultEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "解析请求失败: "+err.Error(), http.StatusBadRequest)
		return
	}

	// 验证必要字段
	if req.From.Email == "" || len(req.To) == 0 || req.Subject == "" {
		http.Error(w, "缺少必要字段", http.StatusBadRequest)
		return
	}

	// 验证发送时间
	if err := validateSendTime(req.Time); err != nil {
		http.Error(w, "时间验证失败: "+err.Error(), http.StatusBadRequest)
		return
	}

	// 处理邮件发送逻辑
	if req.Time == "" {
		// 实时发送
		err := s.sendDefaultEmail(req)
		if err != nil {
			http.Error(w, "发送邮件失败: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("邮件已发送"))
	} else {
		// 定时发送，启动goroutine处理
		go s.scheduleEmail(req)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("邮件已加入定时发送队列"))
	}
}

// renderTemplate 渲染模板
func (s *Server) renderTemplate(templateID string, data map[string]interface{}) (string, error) {
	// 获取模板管理器
	tmplManager := tmpl.GetTemplateManager()

	// 获取模板
	t, err := tmplManager.GetTemplate(templateID)
	if err != nil {
		return "", fmt.Errorf("获取模板失败: %w", err)
	}

	// 渲染模板
	var buf strings.Builder
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("渲染模板失败: %w", err)
	}

	return buf.String(), nil
}

// 在 scheduleEmail 函数中
func (s *Server) scheduleEmail(req DefaultEmailRequest) {
	layout := "2006-01-02-15-04"
	// 使用本地时区解析时间
	sendTime, _ := time.ParseInLocation(layout, req.Time, time.Local)

	duration := time.Until(sendTime)
	log.Printf("邮件将在 %v 后发送", duration)

	time.Sleep(duration)

	err := s.sendDefaultEmail(req)
	if err != nil {
		log.Printf("定时发送邮件失败: %v", err)
	} else {
		log.Printf("定时邮件已成功发送")
	}
}

// validateSendTime时间验证函数
func validateSendTime(sendTimeStr string) error {
	if sendTimeStr == "" {
		return nil
	}

	layout := "2006-01-02-15-04"
	// 使用本地时区解析时间
	sendTime, err := time.ParseInLocation(layout, sendTimeStr, time.Local)
	if err != nil {
		return fmt.Errorf("时间格式不正确，应为 YYYY-MM-DD-HH-mm 格式: %v", err)
	}

	if sendTime.Before(time.Now()) {
		return fmt.Errorf("指定的发送时间已过期，请设置未来的时间")
	}

	return nil
}

// sendDefaultEmail 发送邮件
func (s *Server) sendDefaultEmail(req DefaultEmailRequest) error {
	// 获取默认每日发送限制
	defaultDailyLimit := 500
	viperDailyLimit := viper.GetInt("smtp.default_daily_limit")
	if viperDailyLimit > 0 {
		defaultDailyLimit = viperDailyLimit
	}

	// 根据请求中的邮箱信息选择SMTP配置
	var smtpConfig email.SMTPConfig

	if req.QQEmailAccount != "" && req.QQEmailKey != "" {
		smtpConfig = email.SMTPConfig{
			Host:       "smtp.qq.com",
			Port:       465,
			Username:   req.QQEmailAccount,
			Password:   req.QQEmailKey,
			FromName:   req.From.Name,
			DailyLimit: defaultDailyLimit,
		}
	} else if req.GmailEmailAccount != "" && req.GmailEmailPassword != "" {
		smtpConfig = email.SMTPConfig{
			Host:       "smtp.gmail.com",
			Port:       587,
			Username:   req.GmailEmailAccount,
			Password:   req.GmailEmailPassword,
			FromName:   req.From.Name,
			DailyLimit: defaultDailyLimit,
		}
	} else {
		// 使用默认配置
		var configs []email.SMTPConfig
		if err := viper.UnmarshalKey("smtp.servers", &configs); err != nil {
			return fmt.Errorf("解析SMTP配置失败: %w", err)
		}
		if len(configs) > 0 {
			smtpConfig = configs[0]
		} else {
			return fmt.Errorf("没有可用的SMTP配置")
		}
	}

	// 处理邮件内容
	var body string
	if req.Content.TemplateID != "" {
		// 准备模板数据，确保包含内嵌图片信息
		templateData := req.Content.DynamicData
		if templateData == nil {
			templateData = make(map[string]interface{})
		}

		// 如果有内嵌图片，添加到模板数据中
		if len(req.Content.InlineImages) > 0 {
			templateData["InlineImages"] = req.Content.InlineImages
		}

		// 添加 ReplyTo 信息到模板数据中
		if req.Content.ReplyTo != nil {
			templateData["ReplyTo"] = req.Content.ReplyTo
		}

		// 使用模板
		rendered, err := s.renderTemplate(req.Content.TemplateID, templateData)
		if err != nil {
			return fmt.Errorf("渲染模板失败: %w", err)
		}
		body = rendered
	} else {
		// 使用HTML内容，并处理动态数据替换
		if req.Content.Html != "" {
			body = req.Content.Html
			// 如果有动态数据，在HTML中进行替换
			if req.Content.DynamicData != nil {
				for key, value := range req.Content.DynamicData {
					// 将 {{.key}} 替换为对应的值
					placeholder := fmt.Sprintf("{{.%s}}", key)
					body = strings.ReplaceAll(body, placeholder, fmt.Sprintf("%v", value))
				}
			}
		} else {
			// 如果既没有模板也没有HTML内容，使用文本内容
			body = req.Content.Text
		}
	}

	// 为每个收件人创建独立的发送器实例
	for _, recipient := range req.To {
		// 为每个收件人创建新的发送器
		sender := email.NewSender(smtpConfig)

		var err error
		if len(req.Content.Attachments) > 0 || len(req.Content.InlineImages) > 0 {
			// 转换附件类型
			var attachments []email.Attachment
			for _, a := range req.Content.Attachments {
				attachments = append(attachments, email.Attachment{
					Filename:    a.Filename,
					ContentType: a.ContentType,
					Content:     a.Content,
					URL:         a.URL,
				})
			}

			// 转换内嵌图片类型
			var inlineImages []email.InlineImage
			for _, i := range req.Content.InlineImages {
				// 确保CID格式正确（不包含尖括号，因为在sender.go中会添加）
				cid := i.CID
				if strings.HasPrefix(cid, "<") && strings.HasSuffix(cid, ">") {
					cid = cid[1 : len(cid)-1]
				}

				// 确保ContentType不为空
				contentType := i.ContentType
				if contentType == "" {
					// 根据文件扩展名推断内容类型
					ext := filepath.Ext(i.Filename)
					switch strings.ToLower(ext) {
					case ".jpg", ".jpeg":
						contentType = "image/jpeg"
					case ".png":
						contentType = "image/png"
					case ".gif":
						contentType = "image/gif"
					default:
						contentType = "application/octet-stream"
					}
				}

				inlineImages = append(inlineImages, email.InlineImage{
					CID:         cid,
					Filename:    i.Filename,
					ContentType: contentType,
					Content:     i.Content,
					URL:         i.URL,
				})
			}

			// 使用带附件的发送方法，添加 Reply-To 参数
			var replyToEmail, replyToName string
			if req.Content.ReplyTo != nil {
				replyToEmail = req.Content.ReplyTo.Email
				replyToName = req.Content.ReplyTo.Name
			}
			err = sender.SendEmailWithAttachments(
				recipient.Email,
				req.Subject,
				body,
				attachments,
				inlineImages,
				replyToEmail,
				replyToName,
			)
		} else {
			// 使用普通发送方法，添加 Reply-To 参数
			var replyToEmail, replyToName string
			if req.Content.ReplyTo != nil {
				replyToEmail = req.Content.ReplyTo.Email
				replyToName = req.Content.ReplyTo.Name
			}
			err = sender.SendEmail(recipient.Email, req.Subject, body, replyToEmail, replyToName)
		}

		// 关闭当前发送器
		sender.Close()

		if err != nil {
			log.Printf("发送邮件给 %s 失败: %v", recipient.Email, err)
			return err
		}
	}

	return nil
}

func (s *Server) sendBatch(senderPool *email.SenderPool, workerPool *worker.Pool, recipients []excel.Recipient, subject string, t *template.Template) error {
	var wg sync.WaitGroup
	successCount := 0
	failureCount := 0
	var mu sync.Mutex

	for _, recipient := range recipients {
		wg.Add(1)

		task := func(r excel.Recipient) func() {
			return func() {
				defer wg.Done()

				sender := senderPool.GetAvailableSender()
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

				if err := t.Execute(&body, data); err != nil {
					log.Printf("渲染邮件模板失败 %s: %v", r.Email, err)
					mu.Lock()
					failureCount++
					mu.Unlock()
					return
				}

				// 输出渲染后的邮件内容到命令行
				fmt.Printf("=== 发送给 %s 的邮件内容 ===\n", r.Email)
				fmt.Println(body.String())
				fmt.Println("========================")

				// 重试机制
				retryTimes := viper.GetInt("worker.retry_times")
				var lastErr error

				for attempt := 0; attempt <= retryTimes; attempt++ {
					if attempt > 0 {
						// 简化重试，实际应用中可能需要延迟
						log.Printf("重试发送邮件给 %s (第%d次)", r.Email, attempt)
					}

					if err := sender.SendEmail(r.Email, subject, body.String(), "", ""); err != nil {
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

	wg.Wait()

	log.Printf("邮件处理完成! 成功: %d, 失败: %d, 总计: %d",
		successCount, failureCount, len(recipients))

	return nil
}

// getTemplatePath 根据模板ID获取模板路径
func (s *Server) getTemplatePath(templateID string) string {
	// 可以从配置文件或数据库中获取模板路径映射
	// 这里简单实现，根据ID返回对应文件
	switch templateID {
	case "1":
		return viper.GetString("email.template") // 使用默认模板
	case "2":
		return "templates/notification.html" // 假设有通知模板
	case "3":
		return "templates/welcome.html" // 假设有欢迎模板
	default:
		return viper.GetString("email.template") // 默认模板
	}
}
