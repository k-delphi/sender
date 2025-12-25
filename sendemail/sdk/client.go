// sdk/client.go
package sdk

import (
	"context"
	"time"

	pb "email-sender/api"
	"google.golang.org/grpc"
)

// SMTPConfig SMTP配置
type SMTPConfig struct {
	Host       string
	Port       int
	Username   string
	Password   string
	FromName   string
	DailyLimit int
}

// Recipient 收件人信息
type Recipient struct {
	Name  string
	Email string
	Info  string
}

// SendEmailRequest 发送邮件请求
type SendEmailRequest struct {
	SMTPConfig   SMTPConfig
	Subject      string
	HTMLContent  string
	TemplateID   string
	TemplateData map[string]string
	Recipients   []Recipient
}

// SendEmailResponse 发送邮件响应
type SendEmailResponse struct {
	Success     bool
	Message     string
	SentCount   int
	FailedCount int
}

type EmailSenderClient struct {
	conn   *grpc.ClientConn
	client pb.EmailSenderServiceClient
}

// NewEmailSenderClient 创建新的邮件发送客户端
func NewEmailSenderClient(address string) (*EmailSenderClient, error) {
	// 设置连接超时
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, address, grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		return nil, err
	}

	client := pb.NewEmailSenderServiceClient(conn)

	return &EmailSenderClient{
		conn:   conn,
		client: client,
	}, nil
}

// Close 关闭客户端连接
func (c *EmailSenderClient) Close() error {
	return c.conn.Close()
}

// SendEmail 发送邮件
func (c *EmailSenderClient) SendEmail(ctx context.Context, req *SendEmailRequest) (*SendEmailResponse, error) {
	// 转换请求结构
	pbReq := &pb.SendEmailRequest{
		SmtpConfig: &pb.SMTPConfig{
			Host:       req.SMTPConfig.Host,
			Port:       int32(req.SMTPConfig.Port),
			Username:   req.SMTPConfig.Username,
			Password:   req.SMTPConfig.Password,
			FromName:   req.SMTPConfig.FromName,
			DailyLimit: int32(req.SMTPConfig.DailyLimit),
		},
		Subject:     req.Subject,
		HtmlContent: req.HTMLContent,
		TemplateId:  req.TemplateID,
		Recipients:  make([]*pb.Recipient, len(req.Recipients)),
	}

	// 转换模板数据
	if req.TemplateData != nil {
		pbReq.TemplateData = make(map[string]string)
		for k, v := range req.TemplateData {
			pbReq.TemplateData[k] = v
		}
	}

	// 转换收件人
	for i, recipient := range req.Recipients {
		pbReq.Recipients[i] = &pb.Recipient{
			Name:  recipient.Name,
			Email: recipient.Email,
			Info:  recipient.Info,
		}
	}

	// 发送请求
	pbResp, err := c.client.SendEmail(ctx, pbReq)
	if err != nil {
		return nil, err
	}

	// 转换响应
	resp := &SendEmailResponse{
		Success:     pbResp.Success,
		Message:     pbResp.Message,
		SentCount:   int(pbResp.SentCount),
		FailedCount: int(pbResp.FailedCount),
	}

	return resp, nil
}