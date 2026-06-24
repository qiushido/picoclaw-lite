package vk

import (
	"github.com/qiushido/picoclaw-lite/pkg/bus"
	"github.com/qiushido/picoclaw-lite/pkg/channels"
	"github.com/qiushido/picoclaw-lite/pkg/config"
)

func init() {
	channels.RegisterFactory(
		config.ChannelVK,
		func(channelName, channelType string, cfg *config.Config, b *bus.MessageBus) (channels.Channel, error) {
			bc := cfg.Channels[channelName]
			if bc == nil {
				return nil, channels.ErrSendFailed
			}
			return NewVKChannel(channelName, bc, b)
		},
	)
}
