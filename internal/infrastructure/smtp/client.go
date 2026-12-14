package smtp

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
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

	mu sync.RWMutex
	wg sync.WaitGroup
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	renderer, err := NewRenderer()
	if err != nil {
		return nil, fmt.Errorf("new renderer: %w", err)
	}

	c := &Client{cfg: cfg, renderer: renderer}

	if err := c.connect(ctx); err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	c.wg.Add(1)
	go c.watchConnection(ctx)

	return c, nil
}

func (c *Client) connect(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_ = c.close()

	c.mu.Lock()
	defer c.mu.Unlock()

	c.status = connecting

	addr := net.JoinHostPort(c.cfg.Host, c.cfg.Port)
	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 10 * time.Second},
		Config:    &tls.Config{ServerName: c.cfg.Host},
	}

	conn, err := dialer.DialContext(ctx, "tcp", addr)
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

func (c *Client) watchConnection(ctx context.Context) {
	defer c.wg.Done()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := c.ping(); err != nil {
				if err := c.reconnect(ctx, 3); err != nil {
					_ = c.close()
				}
			}
		}
	}
}

func (c *Client) ping() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client == nil {
		return errors.New("smtp client is nil")
	}

	return c.client.Noop()
}

func (c *Client) reconnect(ctx context.Context, maxAttempts int) error {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	var connectError error

	for range maxAttempts {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := c.connect(ctx); err != nil {
				connectError = err
				continue
			}

			return nil
		}
	}

	return fmt.Errorf("connect: %w", connectError)
}

func (c *Client) EnsureConnected(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	c.mu.RLock()
	if c.client == nil {
		c.mu.RUnlock()
		return errors.New("smtp client is nil")
	}

	if c.status == stopped {
		c.mu.RUnlock()
		return errors.New("client is stopped")
	}

	if c.status == running {
		c.mu.RUnlock()

		if err := c.ping(); err == nil {
			return nil
		}

		if err := c.reconnect(ctx, 2); err != nil {
			return fmt.Errorf("reconnect: %w", err)
		}

		return nil
	}

	if c.status == connecting {
		c.mu.RUnlock()
		time.Sleep(3 * time.Second)

		c.mu.RLock()
		if c.client != nil && c.status == running {
			c.mu.RUnlock()
			return nil
		}

		c.mu.RUnlock()
		if err := c.reconnect(ctx, 3); err != nil {
			return fmt.Errorf("reconnect: %w", err)
		}

		return nil
	}

	c.mu.RUnlock()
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

	if err := c.EnsureConnected(ctx); err != nil {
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
		return fmt.Errorf("smtp client is nil")
	}

	client := c.client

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
		_ = c.closeLocked()
		return fmt.Errorf("client mail from: %w", err)
	}

	if err := client.Rcpt(to); err != nil {
		_ = client.Reset()
		return fmt.Errorf("client recipient: %w", err)
	}

	if err := ctx.Err(); err != nil {
		if err := client.Reset(); err != nil {
			_ = c.closeLocked()
		}

		return err
	}

	writer, err := client.Data()
	if err != nil {
		_ = c.closeLocked()
		return fmt.Errorf("client data: %w", err)
	}

	if _, err := writer.Write(msg); err != nil {
		_ = writer.Close()
		_ = c.closeLocked()
		return fmt.Errorf("writer write: %w", err)
	}

	if err := writer.Close(); err != nil {
		_ = c.closeLocked()
		return fmt.Errorf("close writer: %w", err)
	}

	return nil
}

func (c *Client) closeLocked() error {
	c.status = stopped

	if c.client == nil {
		return nil
	}

	err := c.client.Close()
	c.client = nil

	return err
}

func (c *Client) close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.closeLocked()
}

func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client != nil {
		if err := c.client.Quit(); err != nil {
			if err := c.closeLocked(); err != nil {
				return fmt.Errorf("close smtp client: %w", err)
			}
		}

		c.client = nil
		c.status = stopped
	}

	return nil
}
