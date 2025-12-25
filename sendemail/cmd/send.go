// cmd/send.go
package cmd

import (
	"email-sender/internal/email"
	"email-sender/internal/excel"
	"email-sender/internal/worker"
	"fmt"
	"log"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	excelFile    string
	templateFile string
	dryRun       bool
)

var sendCmd = &cobra.Command{
	Use:   "send",
	Short: "批量发送邮件",
	Long:  `从Excel文件读取收件人信息并批量发送邀请邮件`,
	RunE:  runSend,
}

func init() {
	rootCmd.AddCommand(sendCmd)

	sendCmd.Flags().StringVarP(&excelFile, "excel", "e", "", "Excel文件路径 (必需)")
	sendCmd.Flags().StringVarP(&templateFile, "template", "t", "", "邮件模板文件路径")
	sendCmd.Flags().BoolVar(&dryRun, "dry-run", false, "仅预览，不实际发送")

	sendCmd.MarkFlagRequired("excel")
}

func runSend(cmd *cobra.Command, args []string) error {
	// 验证文件是否存在
	if _, err := os.Stat(excelFile); os.IsNotExist(err) {
		return fmt.Errorf("Excel文件不存在: %s", excelFile)
	}

	// 读取Excel数据
	log.Printf("正在读取Excel文件: %s", excelFile)
	recipients, err := excel.ReadRecipients(excelFile)
	if err != nil {
		return fmt.Errorf("读取Excel文件失败: %w", err)
	}

	log.Printf("成功读取 %d 条收件人信息", len(recipients))

	if dryRun {
		fmt.Printf("预览模式 - 将要发送给以下收件人:\n")
		for i, r := range recipients {
			fmt.Printf("%d. %s (%s)\n", i+1, r.Name, r.Email)
		}
		return nil
	}

	// 创建邮件发送器池
	senderPool, err := email.NewSenderPool()
	if err != nil {
		return fmt.Errorf("创建邮件发送器失败: %w", err)
	}

	// 创建Worker池
	workerPool := worker.NewPool(viper.GetInt("worker.pool_size"))

	// 开始批量发送
	log.Printf("开始批量发送邮件...")
	return senderPool.SendBatch(workerPool, recipients, getTemplate())
}

func getTemplate() string {
	if templateFile != "" {
		return templateFile
	}
	return viper.GetString("email.template")
}
