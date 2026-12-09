package smtp

import (
	"context"
	"mailer/internal/domain/task"
)

type Config struct {
	from string
}

type Client struct {
	cfg Config
}

func New() *Client {
	return &Client{}
}

func (c *Client) Send(ctx context.Context, recipient task.Recipient, template task.Template, data task.Data) error {
	return nil
}
