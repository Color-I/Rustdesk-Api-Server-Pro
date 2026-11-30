// Package mail 极简 SMTP 客户端（标准库实现，无第三方依赖）：
// 支持 STARTTLS 与隐式 SSL(465)。
package mail

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net/smtp"
	"strconv"
	"strings"
)

type Config struct {
	Host string // SMTP 主机
	Port int    // 465=隐式SSL，其他=STARTTLS（如 587/25）
	User string
	Pass string
	From string // 发件人，缺省取 User
}

// Send 发送纯文本邮件。
func Send(cfg Config, to, subject, body string) error {
	if cfg.Host == "" {
		return fmt.Errorf("SMTP 未配置")
	}
	if cfg.From == "" {
		cfg.From = cfg.User
	}
	port := cfg.Port
	if port == 0 {
		port = 587
	}
	addr := cfg.Host + ":" + strconv.Itoa(port)
	useSSL := port == 465

	host := cfg.Host
	auth := smtp.PlainAuth("", cfg.User, cfg.Pass, host)

	from := cfg.From
	toList := strings.Split(to, ",")

	fromAddr := extractAddr(from)
	toAddrs := make([]string, 0, len(toList))
	for _, t := range toList {
		if a := extractAddr(t); a != "" {
			toAddrs = append(toAddrs, a)
		}
	}
	if len(toAddrs) == 0 {
		return fmt.Errorf("收件人地址无效")
	}

	headers := map[string]string{
		"From":         encodeHeader(from),
		"To":           encodeHeader(strings.Join(toList, ", ")),
		"Subject":      encodeHeader(subject),
		"MIME-Version": "1.0",
		"Content-Type": `text/plain; charset="UTF-8"`,
	}
	msg := ""
	for k, v := range headers {
		msg += k + ": " + v + "\r\n"
	}
	msg += "\r\n" + body

	if useSSL {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
		if err != nil {
			return err
		}
		c, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		defer c.Close()
		return sendWithClient(c, auth, fromAddr, toAddrs, msg)
	}

	c, err := smtp.Dial(addr)
	if err != nil {
		return err
	}
	defer c.Close()
	// 尝试 STARTTLS
	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: host}); err != nil {
			return err
		}
	}
	return sendWithClient(c, auth, fromAddr, toAddrs, msg)
}

func sendWithClient(c *smtp.Client, auth smtp.Auth, from string, to []string, msg string) error {
	if ok, _ := c.Extension("AUTH"); ok && auth != nil {
		if err := c.Auth(auth); err != nil {
			return fmt.Errorf("SMTP 认证失败: %w", err)
		}
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	for _, t := range to {
		if err := c.Rcpt(t); err != nil {
			return err
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

// extractAddr 从 "Name <a@b.c>" 提取 a@b.c。
func extractAddr(s string) string {
	if i := strings.LastIndex(s, "<"); i >= 0 {
		if j := strings.Index(s[i:], ">"); j > 0 {
			return strings.TrimSpace(s[i+1 : i+j])
		}
	}
	s = strings.TrimSpace(s)
	if strings.Contains(s, "@") {
		return s
	}
	return ""
}

// encodeHeader 按 RFC 2047 编码非 ASCII（如中文主题/显示名）。
func encodeHeader(s string) string {
	if isASCII(s) {
		return s
	}
	// 简化：整体 base64 编码
	enc := base64String(s)
	return "=?UTF-8?B?" + enc + "?="
}

func isASCII(s string) bool {
	for _, r := range s {
		if r > 127 {
			return false
		}
	}
	return true
}

func base64String(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}
