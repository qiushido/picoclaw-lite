package wecom

import (
	"github.com/qiushido/picoclaw-lite/pkg/bus"
	"github.com/qiushido/picoclaw-lite/pkg/channels"
	"github.com/qiushido/picoclaw-lite/pkg/config"
)

func init() {
	channels.RegisterFactory(
		config.ChannelWeCom,
		func(channelName, channelType string, cfg *config.Config, b *bus.MessageBus) (channels.Channel, error) {
			bc := cfg.Channels[channelName]
			decoded, err := bc.GetDecoded()
			if err != nil {
				return nil, err
			}
			c, ok := decoded.(*config.WeComSettings)
			if !ok {
				return nil, channels.ErrSendFailed
			}
			return NewChannel(bc, c, b)
		},
	)
}
