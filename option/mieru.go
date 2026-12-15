package option

import "github.com/sagernet/sing/common/json/badoption"

type MieruOutboundOptions struct {
	DialerOptions
	ServerOptions
	ServerPortRanges badoption.Listable[string] `json:"server_ports,omitempty"`
	Transport        string                     `json:"transport,omitempty"`
	UserName         string                     `json:"username,omitempty"`
	Password         string                     `json:"password,omitempty"`
	MTU              int32                      `json:"mtu,omitempty"`
	Multiplexing     string                     `json:"multiplexing,omitempty"`
	HandshakeMode    string                     `json:"handshake_mode,omitempty"`
	TrafficPattern   string                     `json:"traffic_pattern,omitempty"`
}

type MieruInboundOptions struct {
	ListenOptions
	Users          []MieruUser `json:"users,omitempty"`
	Transport      string      `json:"transport,omitempty"`
	TrafficPattern string      `json:"traffic_pattern,omitempty"`
	// Deprecated: user hints are always mandatory in mieru v3.41.0+; kept for config compatibility.
	UserHintIsMandatory bool `json:"user_hint_is_mandatory,omitempty"`
	TCPIdleTimeout      int  `json:"tcp_idle_timeout,omitempty"`
}

type MieruUser struct {
	Name     string `json:"name,omitempty"`
	Password string `json:"password,omitempty"`
}
