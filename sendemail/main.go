package main

import (
	"email-sender/cmd"
	"email-sender/internal/lark"
	"email-sender/internal/server"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv" // 添加导入
)

func main() {
	// 添加HTTP服务模式的命令行参数
	httpMode := flag.Bool("http", false, "以HTTP服务模式运行")
	emailService := flag.Bool("email", false, "启动邮件服务")
	larkService := flag.Bool("lark", false, "启动飞书服务")
	port := flag.String("port", "8080", "HTTP服务端口")

	flag.Parse()

	// 如果没有指定特定服务，默认启动邮件服务
	if !*emailService && !*larkService {
		*emailService = true
	}

	if *httpMode {
		// 初始化配置
		cmd.ExecuteConfig()

		// 根据参数启动相应服务
		if *emailService && *larkService {
			// 同时启动邮件和飞书服务
			go startLarkService(*port)
			emailPort := "8081" // 为避免冲突，给邮件服务使用不同端口
			if *port != "8080" {
				// 如果用户指定了端口，邮件服务使用该端口+1
				intPort, err := strconv.Atoi(*port) // 使用标准库函数
				if err != nil {
					log.Fatalf("Invalid port number: %v", err)
				}
				emailPort = strconv.Itoa(intPort + 1)
			}
			go startEmailService(emailPort)

			// 防止主程序退出
			select {}
		} else if *larkService {
			startLarkService(*port)
		} else {
			// 默认启动邮件HTTP服务
			startEmailService(*port)
		}
	} else {
		// 原始命令行模式
		if err := cmd.Execute(); err != nil {
			fmt.Fprintf(os.Stderr, "执行命令时出错: %v\n", err)
			os.Exit(1)
		}
	}
}

func startEmailService(port string) {
	log.Printf("启动邮件服务，端口: %s", port)
	s := server.NewServer(port)
	if err := s.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "HTTP服务启动失败: %v\n", err)
		os.Exit(1)
	}
}

func startLarkService(port string) {
	log.Printf("启动飞书服务，端口: %s", port)
	
	// 创建一个空配置的飞书发送器，因为认证信息将通过请求传递
	config := lark.LarkConfig{
		AppID:     "",  // 空值，将在请求中动态提供
		AppSecret: "",  // 空值，将在请求中动态提供
	}
	sender := lark.NewLarkSender(config)

	log.Printf("Starting Lark HTTP server on port %s", port)
	
	// 注册飞书消息发送的处理函数
	http.HandleFunc("/sendLarkMessages", sender.HandleSendMessage)
	
	// 启动HTTP服务器
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

