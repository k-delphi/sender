// internal/email/sender.go
package email

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	gomail "gopkg.in/gomail.v2"
)

type SMTPConfig struct {
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	Username   string `mapstructure:"username"`
	Password   string `mapstructure:"password"`
	FromName   string `mapstructure:"from_name"`
	DailyLimit int    `mapstructure:"daily_limit"`
}

type Sender struct {
	Config    SMTPConfig
	SentToday int
	mu        sync.Mutex
	// 添加SMTP连接相关字段
	smtpSender gomail.SendCloser
	smtpDialer *gomail.Dialer
}

// 扩展 DefaultEmailRequest 结构体定义
type Attachment struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Content     string `json:"content"` // Base64编码的内容
	URL         string `json:"url"`     // 新增字段
}

type InlineImage struct {
	CID         string `json:"cid"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Content     string `json:"content"`
	URL         string `json:"url"`
}

func NewSender(config SMTPConfig) *Sender {
	d := gomail.NewDialer(config.Host, config.Port, config.Username, config.Password)
	d.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	return &Sender{
		Config:     config,
		SentToday:  0,
		smtpDialer: d,
	}
}

func (s *Sender) CanSend() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.SentToday < s.Config.DailyLimit
}

// 添加创建或获取SMTP连接的方法
func (s *Sender) getSMTPSender() (gomail.SendCloser, error) {
	if s.smtpSender == nil {
		sender, err := s.smtpDialer.Dial()
		if err != nil {
			return nil, err
		}
		s.smtpSender = sender
	}
	return s.smtpSender, nil
}

// 添加关闭SMTP连接的方法
func (s *Sender) Close() {
	if s.smtpSender != nil {
		s.smtpSender.Close()
		s.smtpSender = nil
	}
}

func (s *Sender) SendEmail(to, subject, body string, replyToEmail, replyToName string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.SentToday >= s.Config.DailyLimit {
		return fmt.Errorf("邮箱 %s 今日发送量已达上限", s.Config.Username)
	}

	m := gomail.NewMessage()
	m.SetAddressHeader("From", s.Config.Username, s.Config.FromName)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)
	// 添加 Reply-To 头部（如果提供了 replyToEmail）
	if replyToEmail != "" {
		m.SetAddressHeader("Reply-To", replyToEmail, replyToName)
	}
	// 使用已有的连接或创建新连接
	sender, err := s.getSMTPSender()
	if err != nil {
		// 如果连接失败，尝试重新连接
		s.smtpSender = nil
		sender, err = s.getSMTPSender()
		if err != nil {
			return fmt.Errorf("连接SMTP服务器失败: %w", err)
		}
	}

	// 使用现有连接发送邮件
	if err := gomail.Send(sender, m); err != nil {
		// 如果发送失败，关闭连接，下次重新连接
		s.Close()
		return fmt.Errorf("发送邮件失败: %w", err)
	}

	s.SentToday++
	log.Printf("邮件发送成功: %s -> %s (今日已发送: %d/%d)",
		s.Config.Username, to, s.SentToday, s.Config.DailyLimit)

	return nil
}

// 修改 SendEmailWithAttachments 方法以支持从 URL 下载附件
func (s *Sender) SendEmailWithAttachments(to, subject, body string, attachments []Attachment, inlineImages []InlineImage, replyToEmail, replyToName string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.SentToday >= s.Config.DailyLimit {
		return fmt.Errorf("邮箱 %s 今日发送量已达上限", s.Config.Username)
	}

	m := gomail.NewMessage()
	m.SetAddressHeader("From", s.Config.Username, s.Config.FromName)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)

	// 添加HTML正文
	m.SetBody("text/html", body)
	// 添加 Reply-To 头部（如果提供了 replyToEmail）
	if replyToEmail != "" {
		m.SetAddressHeader("Reply-To", replyToEmail, replyToName)
	}
	// 添加附件
	for _, attachment := range attachments {
		var decodedContent []byte
		var err error

		// 如果提供了URL，则从URL获取附件内容
		if attachment.URL != "" {
			resp, err := http.Get(attachment.URL)
			if err != nil {
				return fmt.Errorf("获取附件URL失败: %w", err)
			}
			defer resp.Body.Close()

			// 检查响应状态码
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("下载附件失败，状态码: %d", resp.StatusCode)
			}

			decodedContent, err = io.ReadAll(resp.Body)
			if err != nil {
				return fmt.Errorf("读取附件内容失败: %w", err)
			}

			// 如果没有指定ContentType，则尝试从响应头获取
			if attachment.ContentType == "" {
				attachment.ContentType = resp.Header.Get("Content-Type")
			}
			log.Printf("附件已下载: %s, ContentType: %s", attachment.Filename, attachment.ContentType)
		} else {
			// 否则使用Base64内容
			decodedContent, err = base64.StdEncoding.DecodeString(attachment.Content)
			if err != nil {
				return fmt.Errorf("解码附件内容失败: %w", err)
			}
		}

		m.Attach(attachment.Filename, gomail.SetCopyFunc(func(w io.Writer) error {
			_, err := w.Write(decodedContent)
			return err
		}), gomail.SetHeader(map[string][]string{
			"Content-Type": {attachment.ContentType},
		}))
	}

	// 添加内嵌图片
	for _, image := range inlineImages {
		var decodedContent []byte
		var err error

		// 如果提供了URL，则从URL获取图片内容
		if image.URL != "" {
			resp, err := http.Get(image.URL)
			if err != nil {
				return fmt.Errorf("获取图片URL失败: %w", err)
			}
			defer resp.Body.Close()

			// 检查响应状态码
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("下载图片失败，状态码: %d", resp.StatusCode)
			}

			// 检查内容类型是否为图片
			contentType := resp.Header.Get("Content-Type")
			if !strings.HasPrefix(contentType, "image/") {
				return fmt.Errorf("URL内容不是有效图片，Content-Type: %s", contentType)
			}

			decodedContent, err = io.ReadAll(resp.Body)
			if err != nil {
				return fmt.Errorf("读取图片内容失败: %w", err)
			}

			// 确保ContentType不为空
			if image.ContentType == "" {
				image.ContentType = contentType
			}

		} else {
			// 否则使用Base64内容
			decodedContent, err = base64.StdEncoding.DecodeString(image.Content)
			if err != nil {
				return fmt.Errorf("解码内嵌图片内容失败: %w", err)
			}
			// 确保ContentType不为空
			if image.ContentType == "" {
				return fmt.Errorf("内嵌图片缺少ContentType")
			}
		}

		// 正确设置内嵌图片
		m.Embed(image.Filename, gomail.SetCopyFunc(func(w io.Writer) error {
			_, err := w.Write(decodedContent)
			return err
		}), gomail.SetHeader(map[string][]string{
			"Content-ID":   {"<" + image.CID + ">"}, // 确保CID格式正确，包含尖括号
			"Content-Type": {image.ContentType},
		}))
	}

	// 使用已有的连接或创建新连接
	sender, err := s.getSMTPSender()
	if err != nil {
		// 如果连接失败，尝试重新连接
		s.smtpSender = nil
		sender, err = s.getSMTPSender()
		if err != nil {
			return fmt.Errorf("连接SMTP服务器失败: %w", err)
		}
	}

	// 使用现有连接发送邮件
	if err := gomail.Send(sender, m); err != nil {
		// 如果发送失败，关闭连接，下次重新连接
		s.Close()
		return fmt.Errorf("发送邮件失败: %w", err)
	}

	s.SentToday++
	log.Printf("邮件发送成功: %s -> %s (今日已发送: %d/%d)",
		s.Config.Username, to, s.SentToday, s.Config.DailyLimit)

	return nil
}
