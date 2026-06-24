package mqtt

import (
	"github.com/qiushido/picoclaw-lite/pkg/bus"
	"github.com/qiushido/picoclaw-lite/pkg/channels"
	"github.com/qiushido/picoclaw-lite/pkg/config"
)

func init() {
	channels.RegisterSafeFactory(
		config.ChannelMQTT,
		func(bc *config.Channel, cfg *config.MQTTSettings, b *bus.MessageBus) (channels.Channel, error) {
			return NewMQTTChannel(bc, cfg, b)
		},
	)
}
