package lark

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log" // 新增日志
	"net/http"
	"sync"
	"time"
)

// LarkConfig 飞书应用配置
type LarkConfig struct {
	AppID     string `yaml:"app_id"`
	AppSecret string `yaml:"app_secret"`
}

// TenantAccessTokenResponse 租户访问凭证响应
type TenantAccessTokenResponse struct {
	Code              int    `json:"code"`
	Msg               string `json:"msg"`
	TenantAccessToken string `json:"tenant_access_token"`
	Expire            int    `json:"expire"`
}

// SendMessageRequest 发送消息请求体
type SendMessageRequest struct {
	ReceiveId     string `json:"receive_id"`                // 接收者ID
	ReceiveIdType string `json:"receive_id_type,omitempty"` // 接收者ID类型，将作为URL参数传递
	MsgType       string `json:"msg_type"`                  // 消息类型，如"text"、"image"、"interactive"等
	Content       string `json:"content"`                   // 消息内容，必须是JSON字符串
	UUID          string `json:"uuid,omitempty"`            // 可选的唯一标识符
	AppID         string `json:"app_id"`                    // 飞书应用ID
	AppSecret     string `json:"app_secret"`                // 飞书应用密钥
}

// SendMessage 发送消息到飞书
func (l *LarkSender) SendMessage(req SendMessageRequest) (*SendMessageResponse, error) {
	// 如果请求中包含AppID和AppSecret，则使用这些值创建新的发送器来获取token
	var token string
	if req.AppID != "" && req.AppSecret != "" {
		// 临时创建一个新的发送器用于获取token
		tempSender := &LarkSender{
			config: LarkConfig{
				AppID:     req.AppID,
				AppSecret: req.AppSecret,
			},
		}
		var err error
		token, err = tempSender.GetTenantAccessToken()
		if err != nil {
			return nil, fmt.Errorf("获取访问令牌失败: %w", err)
		}
	} else {
		// 使用默认的发送器配置获取token
		var err error
		token, err = l.GetTenantAccessToken()
		if err != nil {
			return nil, fmt.Errorf("获取访问令牌失败: %w", err)
		}
	}

	// 确保ReceiveIdType有默认值
	receiveIdType := req.ReceiveIdType
	if receiveIdType == "" {
		receiveIdType = "chat_id" // 修改默认值为 chat_id，避免 open_id 跨应用报错
	}

	// 将Content字段序列化为JSON字符串（修复：若已是字符串，不再二次序列化）
	var contentStr string
	if s := req.Content; true {
		contentStr = s
	} else {
		contentJSON, err := json.Marshal(req.Content)
		if err != nil {
			log.Printf("序列化消息内容失败: %v", err) // 打日志
			return nil, fmt.Errorf("序列化消息内容失败: %w", err)
		}
		contentStr = string(contentJSON)
	}

	// 序列化请求体，但排除AppID和AppSecret字段
	requestToSend := SendMessageRequest{
		ReceiveId: req.ReceiveId,
		MsgType:   req.MsgType,
		Content:   contentStr,
		UUID:      req.UUID,
	}

	jsonBody, err := json.Marshal(requestToSend)
	if err != nil {
		log.Printf("序列化请求体失败: %v", err) // 打日志
		return nil, fmt.Errorf("序列化请求体失败: %w", err)
	}

	// 构建包含receive_id_type参数的URL
	url := fmt.Sprintf("https://open.feishu.cn/open-apis/im/v1/messages?receive_id_type=%s", receiveIdType)

	// 创建HTTP请求
	httpReq, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Printf("创建请求失败: %v", err) // 打日志
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Content-Type", "application/json; charset=utf-8")

	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		log.Printf("发送请求失败: %v", err) // 打日志
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("读取响应失败: %v", err) // 打日志
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var sendResp SendMessageResponse
	if err := json.Unmarshal(respBody, &sendResp); err != nil {
		log.Printf("解析响应失败: %v, body=%s", err, string(respBody)) // 打日志包含原始响应
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if sendResp.Code != 0 {
		// 详细打印出错上下文，避免泄露敏感信息（不打印 token/app_secret）
		log.Printf("发送消息失败: %s (code: %d), url=%s, receive_id_type=%s, receive_id=%s, msg_type=%s, uuid=%s, raw_body=%s",
			sendResp.Msg, sendResp.Code, url, receiveIdType, req.ReceiveId, req.MsgType, req.UUID, string(respBody))
		return nil, fmt.Errorf("发送消息失败: %s (code: %d)", sendResp.Msg, sendResp.Code)
	}

	log.Printf("飞书消息发送成功: message_id=%s, receive_id=%s, msg_type=%s, receive_id_type=%s",
		sendResp.Data.MessageId, req.ReceiveId, req.MsgType, receiveIdType)

	return &sendResp, nil
}

// HandleSendMessage 处理发送消息的HTTP请求
func (l *LarkSender) HandleSendMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Printf("Method not allowed: %s %s", r.Method, r.URL.Path) // 打日志
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 读取请求体
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading request body: %v", err) // 打日志
		http.Error(w, fmt.Sprintf("Error reading request body: %v", err), http.StatusBadRequest)
		return
	}

	// 解析请求体到SendMessageRequest结构体
	var req SendMessageRequest
	if err := json.Unmarshal(body, &req); err != nil {
		log.Printf("Error unmarshaling request body: %v, raw=%s", err, string(body)) // 打日志
		http.Error(w, fmt.Sprintf("Error unmarshaling request body: %v", err), http.StatusBadRequest)
		return
	}

	// 从URL查询参数中获取并设置ReceiveIdType（仅当请求体未提供时）
	query := r.URL.Query()
	if req.ReceiveIdType == "" {
		if receiveIdType := query.Get("receive_id_type"); receiveIdType != "" {
			req.ReceiveIdType = receiveIdType
		}
	}
	// 若未提供，默认使用 chat_id
	if req.ReceiveIdType == "" {
		req.ReceiveIdType = "chat_id"
	}

	// 验证必要字段
	if req.ReceiveId == "" {
		log.Printf("BadRequest: receive_id is required") // 打日志
		http.Error(w, "receive_id is required", http.StatusBadRequest)
		return
	}
	if req.MsgType == "" {
		log.Printf("BadRequest: msg_type is required") // 打日志
		http.Error(w, "msg_type is required", http.StatusBadRequest)
		return
	}

	// 如果请求中包含AppID和AppSecret，使用这些值创建新的发送器
	var sender *LarkSender
	if req.AppID != "" && req.AppSecret != "" {
		// 不打印 AppSecret
		log.Printf("使用请求内的 AppID 进行飞书鉴权: app_id=%s", req.AppID)
		sender = NewLarkSender(LarkConfig{
			AppID:     req.AppID,
			AppSecret: req.AppSecret,
		})
	} else {
		log.Printf("使用默认配置进行飞书鉴权")
		sender = l
	}

	// 使用现有的SendMessage方法发送消息
	response, err := sender.SendMessage(req)
	if err != nil {
		log.Printf("Error sending message: %v", err) // 打日志
		http.Error(w, fmt.Sprintf("Error sending message: %v", err), http.StatusInternalServerError)
		return
	}

	// 设置响应头
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	// 返回响应
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err) // 打日志
		http.Error(w, fmt.Sprintf("Error encoding response: %v", err), http.StatusInternalServerError)
		return
	}
}

// SendMessageResponse 发送消息响应
type SendMessageResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		MessageId string `json:"message_id"`
	} `json:"data"`
}

// LarkSender 飞书发送器
type LarkSender struct {
	config         LarkConfig
	token          string
	tokenExpiresAt time.Time
	mutex          sync.RWMutex
}

// NewLarkSender 创建飞书发送器
func NewLarkSender(config LarkConfig) *LarkSender {
	return &LarkSender{
		config: config,
	}
}

// GetTenantAccessToken 获取租户访问凭证
func (l *LarkSender) GetTenantAccessToken() (string, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	// 检查是否有有效的缓存token
	if !l.tokenExpiresAt.IsZero() && time.Now().Before(l.tokenExpiresAt.Add(-time.Minute)) {
		return l.token, nil
	}

	// 构建请求体
	requestBody := map[string]string{
		"app_id":     l.config.AppID,
		"app_secret": l.config.AppSecret,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求体失败: %w", err)
	}

	// 发送请求
	resp, err := http.Post(
		"https://open.feishu.cn/open-apis/auth/v3/tenant_access_token/internal",
		"application/json; charset=utf-8",
		bytes.NewBuffer(jsonBody),
	)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	// 解析响应
	var tokenResp TenantAccessTokenResponse
	if err := json.Unmarshal(respBody, &tokenResp); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if tokenResp.Code != 0 {
		return "", fmt.Errorf("获取tenant_access_token失败: %s (code: %d)", tokenResp.Msg, tokenResp.Code)
	}

	// 更新缓存的token
	l.token = tokenResp.TenantAccessToken
	l.tokenExpiresAt = time.Now().Add(time.Duration(tokenResp.Expire) * time.Second)

	return l.token, nil
}
