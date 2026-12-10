package smtp

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"mailer/internal/domain/task"
	"mime"
	"net"
	"net/smtp"
	"sync"
	"time"
)

type Config struct {
	Host, Port       string
	From, User, Pass string
}

type Client struct {
	cfg Config

	client   *smtp.Client
	renderer *Renderer
	mu       sync.Mutex
}

func New(cfg Config) (*Client, error) {
	c := &Client{cfg: cfg}

	addr := net.JoinHostPort(c.cfg.Host, c.cfg.Port)
	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 10 * time.Second},
		Config:    &tls.Config{ServerName: c.cfg.Host},
	}

	conn, err := dialer.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("tls dial: %w", err)
	}

	client, err := smtp.NewClient(conn, c.cfg.Host)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("new smtp client: %w", err)
	}

	auth := smtp.PlainAuth("", c.cfg.User, c.cfg.Pass, c.cfg.Host)
	if err := client.Auth(auth); err != nil {
		client.Close()
		return nil, fmt.Errorf("smtp client auth: %w", err)
	}

	renderer, err := NewRenderer()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("new renderer: %w", err)
	}

	c.client = client
	c.renderer = renderer

	return c, nil
}

func (c *Client) Send(ctx context.Context, recipient task.Recipient, template task.Template, data task.Data) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	to := string(recipient)
	msg, err := c.buildMessage(to, template, data)
	if err != nil {
		return fmt.Errorf("build message: %w", err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client == nil {
		return fmt.Errorf("smtp client is closed")
	}

	client := c.client

	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = client.Close()
		case <-done:
		}
	}()

	if err := c.sendMessage(ctx, client, to, msg); err != nil {
		return fmt.Errorf("send message: %w", err)
	}

	return nil
}

func (c *Client) buildMessage(to string, template task.Template, data task.Data) ([]byte, error) {
	subject, body, err := c.renderer.Render(template, data)
	if err != nil {
		return nil, fmt.Errorf("render template: %w", err)
	}

	msg := bytes.NewBuffer(make([]byte, 0, len(body)+256))

	msg.WriteString("From: ")
	msg.WriteString(c.cfg.From)
	msg.WriteString(" <")
	msg.WriteString(c.cfg.User)
	msg.WriteString(">\r\nTo: ")
	msg.WriteString(to)
	msg.WriteString("\r\nSubject: ")
	msg.WriteString(mime.QEncoding.Encode("utf-8", subject))
	msg.WriteString("\r\nMIME-Version: 1.0")
	msg.WriteString("\r\nContent-Type: text/html; charset=\"utf-8\"\r\n\r\n")
	msg.WriteString(body)

	return msg.Bytes(), nil
}

func (c *Client) sendMessage(ctx context.Context, client *smtp.Client, to string, msg []byte) error {
	if err := client.Mail(c.cfg.User); err != nil {
		_ = c.close()
		return fmt.Errorf("client from: %w", err)
	}

	if err := client.Rcpt(to); err != nil {
		_ = c.close()
		return fmt.Errorf("client recipient: %w", err)
	}

	if err := ctx.Err(); err != nil {
		_ = c.close()
		return err
	}

	writer, err := client.Data()
	if err != nil {
		_ = c.close()
		return fmt.Errorf("client data: %w", err)
	}

	if _, err := writer.Write(msg); err != nil {
		_ = c.close()
		return fmt.Errorf("writer write: %w", err)
	}

	if err := writer.Close(); err != nil {
		_ = c.close()
		return fmt.Errorf("close writer: %w", err)
	}

	return nil
}

func (c *Client) close() error {
	if c.client == nil {
		return nil
	}

	defer func() {
		c.client = nil
	}()

	return c.client.Close()
}

func (c *Client) GentleClose() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client != nil {
		if err := c.client.Quit(); err != nil {
			if err := c.close(); err != nil {
				return fmt.Errorf("close smtp client: %w", err)
			}
		}

		c.client = nil
	}

	return nil
}
