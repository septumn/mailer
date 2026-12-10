package smtp

import (
	"context"
	"crypto/tls"
	"fmt"
	"mailer/internal/domain/task"
	"net"
	"net/smtp"
	"sync"
	"time"
)

type Config struct {
	host, port string
	from, pass string
}

type Client struct {
	cfg Config

	client *smtp.Client
	auth   smtp.Auth
	mu     sync.Mutex
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	c := &Client{cfg: cfg}

	addr := net.JoinHostPort(c.cfg.host, c.cfg.port)
	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 10 * time.Second},
		Config:    &tls.Config{ServerName: c.cfg.host},
	}

	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("tls dial: %w", err)
	}

	client, err := smtp.NewClient(conn, c.cfg.host)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("new smtp client: %w", err)
	}

	auth := smtp.PlainAuth("", c.cfg.from, c.cfg.pass, c.cfg.host)
	if err := client.Auth(auth); err != nil {
		client.Close()
		return nil, fmt.Errorf("smtp client auth: %w", err)
	}

	c.client = client
	c.auth = auth

	return c, nil
}

func (c *Client) Send(ctx context.Context, recipient task.Recipient, template task.Template, data task.Data) error {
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
	}

	return nil
}
