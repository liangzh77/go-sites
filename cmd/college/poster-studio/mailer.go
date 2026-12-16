package main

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

type MailerConfig struct {
	Host string
	Port int
	User string
	Pass string
	From string
}

type MailSender struct {
	Cfg      MailerConfig
	TestHook func(toEmail, code string, isNewUser bool) error
}

func NewMailSender(cfg MailerConfig) *MailSender {
	if cfg.Port <= 0 {
		cfg.Port = 465
	}
	if cfg.From == "" {
		cfg.From = cfg.User
	}
	return &MailSender{Cfg: cfg}
}

func (s *MailSender) Configured() bool {
	return s != nil &&
		strings.TrimSpace(s.Cfg.Host) != "" &&
		strings.TrimSpace(s.Cfg.User) != "" &&
		strings.TrimSpace(s.Cfg.Pass) != ""
}

func (s *MailSender) SendVerificationCode(ctx context.Context, toEmail, code string, isNewUser bool) error {
	if s != nil && s.TestHook != nil {
		return s.TestHook(toEmail, code, isNewUser)
	}
	if !s.Configured() {
		log.Printf("[mailer-dev] SMTP 未配置，向 %s 发送验证码 %s (new=%v)", toEmail, code, isNewUser)
		return nil
	}

	fromAddr := extractBareAddress(s.Cfg.From)
	if fromAddr == "" {
		fromAddr = extractBareAddress(s.Cfg.User)
	}
	displayFrom := fmt.Sprintf("%s <%s>", mime.BEncoding.Encode("UTF-8", "Poster Studio 学术海报工作台"), fromAddr)

	subjectText := fmt.Sprintf("Poster Studio 邮箱验证码：%s", code)
	encodedSubject := mime.BEncoding.Encode("UTF-8", subjectText)

	bonusLine := "验证成功后即可登录您的 Poster Studio 账号。"
	if isNewUser {
		bonusLine = fmt.Sprintf("首次绑定验证成功后，系统将为您额外赠送 <strong>%d 积分</strong>，并自动合并本机剩余体验积分与历史海报项目。", RegisterGiftCredits)
	}

	htmlBody := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<body style="margin:0;padding:24px;background:#f1f5f9;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC',sans-serif;color:#0f172a;">
  <div style="max-width:480px;margin:0 auto;background:#ffffff;border:1px solid #cbd5e1;border-radius:14px;padding:28px 30px;">
    <div style="font-size:13px;font-weight:700;letter-spacing:0.06em;color:#1f6fb2;margin-bottom:8px;">POSTER STUDIO · 学术海报工作台</div>
    <h2 style="margin:0 0 14px;font-size:20px;color:#0f3460;">您的邮箱验证码</h2>
    <p style="margin:0 0 18px;font-size:14px;line-height:1.6;color:#475569;">%s</p>
    <div style="padding:16px 20px;background:#f0f7ff;border:1px solid #bae0fd;border-radius:10px;text-align:center;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:30px;font-weight:700;letter-spacing:0.28em;color:#0f3460;">%s</div>
    <p style="margin:18px 0 0;font-size:12.5px;line-height:1.6;color:#64748b;">验证码 10 分钟内有效，请勿泄露给他人。如非本人操作，请忽略此邮件。</p>
  </div>
</body>
</html>`, bonusLine, code)

	var msgIDBuf [8]byte
	_, _ = rand.Read(msgIDBuf[:])
	domain := "poster-studio.local"
	if at := strings.IndexByte(fromAddr, '@'); at > 0 && at+1 < len(fromAddr) {
		domain = fromAddr[at+1:]
	}
	msgID := fmt.Sprintf("<%d.%s@%s>", time.Now().UnixNano(), hex.EncodeToString(msgIDBuf[:]), domain)

	var msg strings.Builder
	fmt.Fprintf(&msg, "From: %s\r\n", displayFrom)
	fmt.Fprintf(&msg, "To: %s\r\n", toEmail)
	fmt.Fprintf(&msg, "Subject: %s\r\n", encodedSubject)
	fmt.Fprintf(&msg, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&msg, "Message-ID: %s\r\n", msgID)
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n\r\n")
	msg.WriteString(htmlBody)

	return s.sendRaw(ctx, fromAddr, toEmail, []byte(msg.String()))
}

func (s *MailSender) sendRaw(ctx context.Context, fromAddr, toAddr string, payload []byte) error {
	addr := fmt.Sprintf("%s:%d", s.Cfg.Host, s.Cfg.Port)
	dialCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	var client *smtp.Client
	tlsCfg := &tls.Config{
		ServerName: s.Cfg.Host,
		MinVersion: tls.VersionTLS12,
	}

	if s.Cfg.Port == 465 {
		dialer := &tls.Dialer{
			NetDialer: &net.Dialer{Timeout: 12 * time.Second},
			Config:    tlsCfg,
		}
		conn, err := dialer.DialContext(dialCtx, "tcp", addr)
		if err != nil {
			return fmt.Errorf("smtp tls dial %s: %w", addr, err)
		}
		_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
		c, err := smtp.NewClient(conn, s.Cfg.Host)
		if err != nil {
			_ = conn.Close()
			return fmt.Errorf("smtp client init: %w", err)
		}
		client = c
	} else {
		var nd net.Dialer
		conn, err := nd.DialContext(dialCtx, "tcp", addr)
		if err != nil {
			return fmt.Errorf("smtp dial %s: %w", addr, err)
		}
		_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
		c, err := smtp.NewClient(conn, s.Cfg.Host)
		if err != nil {
			_ = conn.Close()
			return fmt.Errorf("smtp client init: %w", err)
		}
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(tlsCfg); err != nil {
				_ = c.Close()
				return fmt.Errorf("smtp starttls: %w", err)
			}
		}
		client = c
	}
	defer client.Close()

	auth := smtp.PlainAuth("", s.Cfg.User, s.Cfg.Pass, s.Cfg.Host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth failed: %w", err)
	}
	if err := client.Mail(fromAddr); err != nil {
		return fmt.Errorf("smtp MAIL FROM: %w", err)
	}
	if err := client.Rcpt(toAddr); err != nil {
		return fmt.Errorf("smtp RCPT TO: %w", err)
	}
	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA: %w", err)
	}
	if _, err := wc.Write(payload); err != nil {
		_ = wc.Close()
		return fmt.Errorf("smtp write body: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("smtp close body: %w", err)
	}
	_ = client.Quit()
	return nil
}

func extractBareAddress(s string) string {
	s = strings.TrimSpace(s)
	if lt := strings.IndexByte(s, '<'); lt >= 0 {
		if gt := strings.IndexByte(s[lt:], '>'); gt > 1 {
			return strings.TrimSpace(s[lt+1 : lt+gt])
		}
	}
	return s
}
