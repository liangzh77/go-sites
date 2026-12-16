package hub

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"log"
	"mime"
	"net"
	"net/smtp"
	"strings"
	"time"
)

type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
	From string
}

type Mailer struct {
	Cfg      SMTPConfig
	TestHook func(toEmail, purpose, code string) error
}

func NewMailer(cfg SMTPConfig) *Mailer {
	if cfg.Port <= 0 {
		cfg.Port = 465
	}
	if cfg.From == "" {
		cfg.From = cfg.User
	}
	return &Mailer{Cfg: cfg}
}

func (m *Mailer) Configured() bool {
	return m != nil && strings.TrimSpace(m.Cfg.Host) != "" && strings.TrimSpace(m.Cfg.User) != "" && strings.TrimSpace(m.Cfg.Pass) != ""
}

func (m *Mailer) SendVerificationCode(ctx context.Context, toEmail, purpose, code string) error {
	if m != nil && m.TestHook != nil {
		return m.TestHook(toEmail, purpose, code)
	}
	if !m.Configured() {
		log.Printf("[college-hub-mailer-dev] SMTP 未配置，向 %s 发送验证码 %s (purpose=%s)", toEmail, code, purpose)
		return nil
	}

	fromAddr := extractBareAddress(m.Cfg.From)
	if fromAddr == "" {
		fromAddr = extractBareAddress(m.Cfg.User)
	}
	displayFrom := fmt.Sprintf("%s <%s>", mime.BEncoding.Encode("UTF-8", "高校科研工具中心"), fromAddr)

	actionDesc := "登录或注册高校科研工具中心统一账号"
	switch purpose {
	case "deactivate":
		actionDesc = "确认停用（可恢复）您的高校科研工具中心账号"
	case "delete":
		actionDesc = "确认永久删除您的高校科研工具中心账号（此操作不可恢复）"
	}

	subjectText := fmt.Sprintf("高校科研工具中心验证码：%s", code)
	encodedSubject := mime.BEncoding.Encode("UTF-8", subjectText)

	htmlBody := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<body style="margin:0;padding:24px;background:#f5f6f8;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC',sans-serif;color:#18181b;">
  <div style="max-width:480px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:14px;padding:28px 30px;">
    <div style="font-size:12px;font-weight:700;letter-spacing:0.08em;color:#1d4ed8;margin-bottom:8px;">高校科研工具中心 · COLLEGE HUB</div>
    <h2 style="margin:0 0 14px;font-size:20px;color:#0f172a;">您的邮箱验证码</h2>
    <p style="margin:0 0 18px;font-size:14px;line-height:1.6;color:#475569;">您正在进行的操作：<strong>%s</strong>。</p>
    <div style="padding:16px 20px;background:#eff6ff;border:1px solid #bfdbfe;border-radius:10px;text-align:center;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:30px;font-weight:700;letter-spacing:0.28em;color:#0f172a;">%s</div>
    <p style="margin:18px 0 0;font-size:12.5px;line-height:1.6;color:#64748b;">验证码 10 分钟内有效，请勿向他人泄露。如非本人操作，请忽略此邮件。</p>
  </div>
</body>
</html>`, actionDesc, code)

	var msgIDBuf [8]byte
	_, _ = rand.Read(msgIDBuf[:])
	domain := "college-hub.local"
	if at := strings.IndexByte(fromAddr, '@'); at > 0 && at+1 < len(fromAddr) {
		domain = fromAddr[at+1:]
	}
	msgID := fmt.Sprintf("<%d.%s@%s>", time.Now().UnixNano(), hex.EncodeToString(msgIDBuf[:]), domain)

	var msg strings.Builder
	fmt.Fprintf(&msg, "From: %s\r\n", displayFrom)
	fmt.Fprintf(&msg, "To: <%s>\r\n", toEmail)
	fmt.Fprintf(&msg, "Subject: %s\r\n", encodedSubject)
	fmt.Fprintf(&msg, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&msg, "Message-ID: %s\r\n", msgID)
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n\r\n")
	msg.WriteString(htmlBody)

	addr := net.JoinHostPort(m.Cfg.Host, fmt.Sprintf("%d", m.Cfg.Port))
	auth := smtp.PlainAuth("", m.Cfg.User, m.Cfg.Pass, m.Cfg.Host)

	dialer := &net.Dialer{Timeout: 12 * time.Second}
	tlsCfg := &tls.Config{ServerName: m.Cfg.Host, MinVersion: tls.VersionTLS12}

	var client *smtp.Client
	var err error
	if m.Cfg.Port == 465 {
		conn, dErr := tls.DialWithDialer(dialer, "tcp", addr, tlsCfg)
		if dErr != nil {
			return dErr
		}
		client, err = smtp.NewClient(conn, m.Cfg.Host)
	} else {
		conn, dErr := dialer.DialContext(ctx, "tcp", addr)
		if dErr != nil {
			return dErr
		}
		client, err = smtp.NewClient(conn, m.Cfg.Host)
		if err == nil {
			if ok, _ := client.Extension("STARTTLS"); ok {
				if tErr := client.StartTLS(tlsCfg); tErr != nil {
					_ = client.Close()
					return tErr
				}
			}
		}
	}
	if err != nil {
		return err
	}
	defer client.Close()

	if err := client.Auth(auth); err != nil {
		return err
	}
	if err := client.Mail(fromAddr); err != nil {
		return err
	}
	if err := client.Rcpt(toEmail); err != nil {
		return err
	}
	wc, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write([]byte(msg.String())); err != nil {
		_ = wc.Close()
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func extractBareAddress(raw string) string {
	s := strings.TrimSpace(raw)
	if lt := strings.IndexByte(s, '<'); lt >= 0 {
		if gt := strings.IndexByte(s[lt+1:], '>'); gt > 0 {
			return strings.TrimSpace(s[lt+1 : lt+1+gt])
		}
	}
	return s
}
