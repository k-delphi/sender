package template

import (
    "fmt"
    "html/template"
    "sync"
    
    "github.com/spf13/viper"
)

type TemplateManager struct {
    templates map[string]*template.Template
    mu        sync.RWMutex
}

var (
    manager *TemplateManager
    once    sync.Once
)

// 获取单例模板管理器
func GetTemplateManager() *TemplateManager {
    once.Do(func() {
        manager = &TemplateManager{
            templates: make(map[string]*template.Template),
        }
        manager.loadDefaultTemplates()
    })
    return manager
}

// 加载默认模板
func (tm *TemplateManager) loadDefaultTemplates() {
    // 加载默认模板
    defaultTemplate := viper.GetString("email.template")
    if defaultTemplate != "" {
        if tmpl, err := template.ParseFiles(defaultTemplate); err == nil {
            tm.templates["1"] = tmpl // 默认模板ID为1
        }
    }
    
    // 加载配置文件中定义的模板映射
    mappings := viper.GetStringMapString("templates.mappings")
    for id, path := range mappings {
        if id != "1" { // 避免重复加载默认模板
            if tmpl, err := template.ParseFiles(path); err == nil {
                tm.mu.Lock()
                tm.templates[id] = tmpl
                tm.mu.Unlock()
            }
        }
    }
}

// 根据ID获取模板
func (tm *TemplateManager) GetTemplate(id string) (*template.Template, error) {
    tm.mu.RLock()
    tmpl, exists := tm.templates[id]
    tm.mu.RUnlock()
    
    if !exists {
        return nil, fmt.Errorf("模板 %s 不存在", id)
    }
    
    return tmpl, nil
}

// 添加模板
func (tm *TemplateManager) AddTemplate(id, path string) error {
    tmpl, err := template.ParseFiles(path)
    if err != nil {
        return fmt.Errorf("解析模板文件失败: %w", err)
    }
    
    tm.mu.Lock()
    defer tm.mu.Unlock()
    tm.templates[id] = tmpl
    
    return nil
}

// 删除模板
func (tm *TemplateManager) RemoveTemplate(id string) {
    tm.mu.Lock()
    defer tm.mu.Unlock()
    delete(tm.templates, id)
}