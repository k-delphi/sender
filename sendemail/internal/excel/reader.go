// internal/excel/reader.go
package excel

import (
	"errors"
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

type Recipient struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Info  string `json:"info,omitempty"` // 额外信息
}

func ReadRecipients(filePath string) ([]Recipient, error) {
	file, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开Excel文件失败: %w", err)
	}
	defer file.Close()

	// 获取第一个工作表
	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("Excel文件中没有工作表")
	}

	sheetName := sheets[0]
	rows, err := file.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("读取工作表数据失败: %w", err)
	}

	if len(rows) <= 1 {
		return nil, errors.New("Excel文件中没有有效数据行")
	}

	var recipients []Recipient

	// 假设第一行是标题行，从第二行开始读取数据
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) < 2 {
			continue // 跳过不完整的行
		}

		recipient := Recipient{
			Name:  strings.TrimSpace(row[0]),
			Email: strings.TrimSpace(row[1]),
		}

		// 如果有第三列，作为额外信息
		if len(row) > 2 {
			recipient.Info = strings.TrimSpace(row[2])
		}

		// 验证邮箱地址不为空且包含@
		if recipient.Email == "" || !strings.Contains(recipient.Email, "@") {
			continue
		}

		recipients = append(recipients, recipient)
	}

	if len(recipients) == 0 {
		return nil, errors.New("没有找到有效的收件人信息")
	}

	return recipients, nil
}
