package boxapi

import (
	"context"
	"net"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/dialer"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/metadata"
)

func DialContext(ctx context.Context, box *box.Box, tracker adapter.ConnectionTracker, network, addr string) (net.Conn, error) {
	defOutboundTag := box.Outbound().Default().Tag()
	outboundDialer, err := dialer.NewDetour(box.Outbound(), option.OutboundReference{Tag: defOutboundTag}, true)
	if err != nil {
		return nil, err
	}
	conn, err := outboundDialer.DialContext(ctx, network, metadata.ParseSocksaddr(addr))
	if err != nil {
		return nil, err
	}
	if ss, ok := tracker.(*SbStatsService); ok && ss != nil {
		conn = ss.RoutedConnectionInternal("", defOutboundTag, "", conn, false)
	}
	return conn, nil
}
