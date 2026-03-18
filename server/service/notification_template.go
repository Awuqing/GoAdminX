package service

import (
	"bytes"
	"text/template"
)

// NotificationTemplate 通知模板引擎
// 支持 Go text/template 语法的变量替换
//
// 模板示例: "您好 {{.Username}}，您的工单 #{{.TicketID}} 已被处理。"
// 变量: map[string]interface{}{"Username": "张三", "TicketID": 1001}

// RenderTemplate 渲染通知模板
func RenderTemplate(tmplText string, data map[string]interface{}) (string, error) {
	tmpl, err := template.New("notification").Parse(tmplText)
	if err != nil {
		return tmplText, err // 解析失败返回原文
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return tmplText, err
	}
	return buf.String(), nil
}

// 内置模板常量
var BuiltinTemplates = map[string]string{
	"ticket_assigned":   "您好 {{.Username}}，工单 #{{.TicketID}}「{{.Title}}」已分配给您，请及时处理。",
	"ticket_resolved":   "您好 {{.Username}}，您提交的工单 #{{.TicketID}}「{{.Title}}」已处理完成。",
	"workflow_pending":  "您有一条新的审批待办：{{.Title}}（流程：{{.WorkflowName}}，当前步骤：第{{.Step}}步）。",
	"workflow_approved": "您发起的审批「{{.Title}}」已通过。",
	"workflow_rejected": "您发起的审批「{{.Title}}」已被驳回。原因：{{.Comment}}",
	"system_announce":   "系统公告：{{.Content}}",
	"user_welcome":      "欢迎 {{.Username}} 加入系统，您的默认密码为 {{.Password}}，请尽快修改。",
}
