package notification

import (
	"context"

	gmcore_bundle "github.com/gmcorenet/sdk/gmcore-bundle"
)

func init() {
}

type Channel string

const (
	ChannelEmail   Channel = "email"
	ChannelSlack   Channel = "slack"
	ChannelTelegram Channel = "telegram"
	ChannelPush    Channel = "push"
)

type Notification struct {
	ID        string
	Channel   Channel
	From      string
	To        []string
	Subject   string
	Body      string
	Template  string
	Data      map[string]interface{}
	Priority  int
}

type ChannelHandler interface {
	Channel() Channel
	Send(notification Notification) error
	Supports(notification Notification) bool
}

type TemplateLoader interface {
	Load(name string, data map[string]interface{}) (string, error)
}

type BatchSender interface {
	Queue(notification Notification) error
	Flush() ([]Notification, []error)
	Size() int
}

type Bundle struct {
	gmcore_bundle.BaseBundle
	handlers    map[Channel]ChannelHandler
	templateLoader TemplateLoader
	batchSender BatchSender
}

func NewBundle() *Bundle {
	return &Bundle{
		handlers: make(map[Channel]ChannelHandler),
	}
}

func (b *Bundle) Name() string { return "notification-bundle" }

func (b *Bundle) Boot(ctx context.Context) error {
	return nil
}

func (b *Bundle) Shutdown() error {
	return nil
}

func (b *Bundle) RegisterHandler(handler ChannelHandler) {
	b.handlers[handler.Channel()] = handler
}

func (b *Bundle) Send(notification Notification) error {
	handler, ok := b.handlers[notification.Channel]
	if !ok {
		return nil
	}
	return handler.Send(notification)
}

func (b *Bundle) Queue(notification Notification) error {
	if b.batchSender != nil {
		return b.batchSender.Queue(notification)
	}
	return b.Send(notification)
}

func (b *Bundle) Flush() {
	if b.batchSender != nil {
		b.batchSender.Flush()
	}
}
