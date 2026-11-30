package notify

import (
	"context"
	"errors"
	"time"

	"github.com/wangwanjie/gately/internal/mailer"
)

// 确保通知模块实现 mailer.Sender
var _ mailer.Sender = (*Module)(nil)

// mailTimeout 为发送带附件邮件的总超时：附件可达数十 MB，比普通通知留更长时间。
const mailTimeout = 3 * time.Minute

// MailChannels 返回已启用的邮件渠道。
func (m *Module) MailChannels() []mailer.Channel {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []mailer.Channel{}
	for _, c := range m.cfg.Channels {
		if c.Kind == KindSMTP && c.Enable {
			out = append(out, mailer.Channel{Key: c.Key, Name: c.Name, To: c.Target})
		}
	}
	return out
}

// SendMail 经指定邮件渠道发送一封邮件，收件人取渠道配置。失败时错误中的密码已脱敏。
func (m *Module) SendMail(ctx context.Context, key, subject, text string, att *mailer.Attachment) error {
	m.mu.Lock()
	var ch Channel
	found := false
	for _, c := range m.cfg.Channels {
		if c.Key == key && c.Kind == KindSMTP && c.Enable {
			ch, found = c, true
			break
		}
	}
	ch.Proxy = effectiveProxy(ch, m.cfg.Settings)
	m.mu.Unlock()
	if !found {
		return errors.New("邮件渠道不存在或未启用")
	}
	ctx, cancel := context.WithTimeout(ctx, mailTimeout)
	defer cancel()
	return redactSecretErr(ch, smtpDeliverFn(ctx, ch, subject, text, att))
}

// smtpDeliverFn 允许测试替换实际发送。
var smtpDeliverFn = smtpDeliver
