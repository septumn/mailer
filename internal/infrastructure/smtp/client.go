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

type Status string

const (
	running    Status = "running"
	connecting Status = "connecting"
	stopped    Status = "stopped"
)

type Client struct {
	cfg Config

	client   *smtp.Client
	renderer *Renderer
	status   Status
	mu       sync.RWMutex
}

func New(cfg Config) (*Client, error) {
	renderer, err := NewRenderer()
	if err != nil {
		return nil, fmt.Errorf("new renderer: %w", err)
	}

	c := &Client{cfg: cfg, renderer: renderer}

	c.mu.Lock()
	defer c.mu.Unlock()
	if err := connect(c); err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	return c, nil
}

func connect(c *Client) error {
	c.status = connecting

	addr := net.JoinHostPort(c.cfg.Host, c.cfg.Port)
	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 10 * time.Second},
		Config:    &tls.Config{ServerName: c.cfg.Host},
	}

	conn, err := dialer.Dial("tcp", addr)
	if err != nil {
		c.status = stopped

		return fmt.Errorf("dialer dial: %w", err)
	}

	client, err := smtp.NewClient(conn, c.cfg.Host)
	if err != nil {
		conn.Close()
		c.status = stopped

		return fmt.Errorf("smtp new client: %w", err)
	}

	auth := smtp.PlainAuth("", c.cfg.User, c.cfg.Pass, c.cfg.Host)
	if err := client.Auth(auth); err != nil {
		client.Close()
		c.status = stopped

		return fmt.Errorf("smtp client auth: %w", err)
	}

	c.client = client
	c.status = running

	return nil
}

func (c *Client) reconnect() error {
	_ = c.close()

	if err := connect(c); err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	return nil
}

func (c *Client) EnsureConnected() error {
	c.mu.Lock()

	if c.client != nil && c.status == running {
		c.mu.Unlock()
		return nil
	}

	if c.status == connecting {
		c.mu.Unlock()
		time.Sleep(3 * time.Second)

		c.mu.Lock()
		if c.status != running {
			if err := c.reconnect(); err != nil {
				c.mu.Unlock()
				return fmt.Errorf("smtp client reconnect: %w", err)
			}
		}
	}

	if c.client == nil || c.status != running {
		if err := c.reconnect(); err != nil {
			c.mu.Unlock()
			return fmt.Errorf("smtp client reconnect: %w", err)
		}
	}

	c.mu.Unlock()
	return nil
}

func (c *Client) GetStatus() Status {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.status
}

func (c *Client) Send(ctx context.Context, recipient task.Recipient, template task.Template, data task.Data) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := c.EnsureConnected(); err != nil {
		return fmt.Errorf("ensure connected: %w", err)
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
		_ = client.Reset()
		return fmt.Errorf("client recipient: %w", err)
	}

	if err := ctx.Err(); err != nil {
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
	c.status = stopped

	if c.client == nil {
		return nil
	}

	err := c.client.Close()
	c.client = nil

	return err
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client != nil {
		if err := c.client.Quit(); err != nil {
			if err := c.close(); err != nil {
				return fmt.Errorf("close smtp client: %w", err)
			}
		}

		c.client = nil
		c.status = stopped
	}

	return nil
}
