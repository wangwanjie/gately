// Package mailer 定义「经通知中心的邮件渠道发送带附件邮件」的最小接口，
// 由通知模块实现、配置备份模块使用，两个模块之间不直接依赖（任一可以不编译）。
package mailer

import "context"

// Channel 是一个可用的邮件渠道。
type Channel struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	// To 为该渠道配置的收件人（逗号分隔）
	To string `json:"to"`
}

// Attachment 是邮件附件。
type Attachment struct {
	Name string
	Data []byte
}

// Sender 经邮件渠道发送邮件。
type Sender interface {
	// MailChannels 返回已启用的邮件（SMTP）渠道
	MailChannels() []Channel
	// SendMail 经 key 对应的邮件渠道发送一封邮件；收件人取渠道配置，调用方无法指定
	SendMail(ctx context.Context, key, subject, text string, att *Attachment) error
}
