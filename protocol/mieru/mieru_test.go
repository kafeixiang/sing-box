package mieru

import (
	"context"
	"encoding/json"
	"net"
	"testing"

	"github.com/sagernet/sing-box/option"
	M "github.com/sagernet/sing/common/metadata"

	mierucommon "github.com/enfein/mieru/v3/apis/common"
	mierumodel "github.com/enfein/mieru/v3/apis/model"
	mieruserver "github.com/enfein/mieru/v3/apis/server"
	mierutp "github.com/enfein/mieru/v3/apis/trafficpattern"
	mierupb "github.com/enfein/mieru/v3/pkg/appctl/appctlpb"
	"google.golang.org/protobuf/proto"
)

func baseMieruInboundOptions() option.MieruInboundOptions {
	return option.MieruInboundOptions{
		ListenOptions: option.ListenOptions{
			ListenPort: 8964,
		},
		Transport: "TCP",
		Users: []option.MieruUser{
			{
				Name:     "testuser",
				Password: "testpassword",
			},
		},
	}
}

func TestBuildMieruServerConfigAdvancedSettings(t *testing.T) {
	testCases := []struct {
		name                    string
		userHintIsMandatory     bool
		tcpIdleTimeout          int
		wantErr                 bool
		wantAdvancedSettingsNil bool
		wantUserHintIsMandatory bool
		wantTCPIdleTimeout      string
	}{
		{
			name:                    "default_unset",
			wantAdvancedSettingsNil: true,
		},
		{
			name:               "tcp_idle_timeout_minimum",
			tcpIdleTimeout:     60,
			wantTCPIdleTimeout: "60s",
		},
		{
			name:               "tcp_idle_timeout_1800",
			tcpIdleTimeout:     1800,
			wantTCPIdleTimeout: "1800s",
		},
		{
			name:                    "user_hint_only",
			userHintIsMandatory:     true,
			wantUserHintIsMandatory: true,
		},
		{
			name:                    "both_advanced_settings",
			userHintIsMandatory:     true,
			tcpIdleTimeout:          1800,
			wantUserHintIsMandatory: true,
			wantTCPIdleTimeout:      "1800s",
		},
		{
			name:           "tcp_idle_timeout_too_small",
			tcpIdleTimeout: 59,
			wantErr:        true,
		},
		{
			name:           "tcp_idle_timeout_negative",
			tcpIdleTimeout: -1,
			wantErr:        true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			opts := baseMieruInboundOptions()
			opts.UserHintIsMandatory = tc.userHintIsMandatory
			opts.TCPIdleTimeout = tc.tcpIdleTimeout

			cfg, _, err := buildMieruServerConfig(context.Background(), opts)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			adv := cfg.Config.GetAdvancedSettings()
			if tc.wantAdvancedSettingsNil {
				if adv != nil {
					t.Fatalf("expected nil AdvancedSettings, got %v", adv)
				}
			} else {
				if adv == nil {
					t.Fatalf("expected non-nil AdvancedSettings, got nil")
				}
				if adv.GetUserHintIsMandatory() != tc.wantUserHintIsMandatory {
					t.Fatalf("UserHintIsMandatory = %v, want %v", adv.GetUserHintIsMandatory(), tc.wantUserHintIsMandatory)
				}
				if adv.GetTcpIdleTimeout() != tc.wantTCPIdleTimeout {
					t.Fatalf("TcpIdleTimeout = %q, want %q", adv.GetTcpIdleTimeout(), tc.wantTCPIdleTimeout)
				}
			}

			s := mieruserver.NewServer()
			if err := s.Store(cfg); err != nil {
				t.Fatalf("mieru server Store failed: %v", err)
			}
		})
	}
}

func TestMieruInboundOptionsJSON(t *testing.T) {
	raw := `{
		"listen_port": 8964,
		"transport": "TCP",
		"users": [{"name": "baozi", "password": "secret"}],
		"user_hint_is_mandatory": true,
		"tcp_idle_timeout": 1800
	}`

	var opts option.MieruInboundOptions
	if err := json.Unmarshal([]byte(raw), &opts); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if !opts.UserHintIsMandatory {
		t.Fatalf("UserHintIsMandatory = false, want true")
	}
	if opts.TCPIdleTimeout != 1800 {
		t.Fatalf("TCPIdleTimeout = %d, want 1800", opts.TCPIdleTimeout)
	}

	cfg, _, err := buildMieruServerConfig(context.Background(), opts)
	if err != nil {
		t.Fatalf("buildMieruServerConfig failed: %v", err)
	}
	if got := cfg.Config.GetAdvancedSettings().GetTcpIdleTimeout(); got != "1800s" {
		t.Fatalf("TcpIdleTimeout = %q, want %q", got, "1800s")
	}
}

func TestMieruV341TCPFragmentTrafficPattern(t *testing.T) {
	// 1. Base64-encoded v3.41.0 TrafficPattern with new TCPFragment fields
	pbPattern := &mierupb.TrafficPattern{
		TcpFragment: &mierupb.TCPFragment{
			Enable:       proto.Bool(true),
			MaxSleepMs:   proto.Int32(10),
			Target:       mierupb.TCPFragmentTarget_TCP_FRAGMENT_TARGET_FIRST_WRITE.Enum(),
			MinLen:       proto.Int32(8),
			MaxLen:       proto.Int32(16),
			MaxFragments: proto.Int32(2),
		},
	}
	encoded := mierutp.Encode(pbPattern)
	if encoded == "" {
		t.Fatalf("mierutp.Encode returned empty string")
	}

	opts := option.MieruOutboundOptions{
		ServerOptions:  option.ServerOptions{Server: "127.0.0.1", ServerPort: 8443},
		Transport:      "TCP",
		UserName:       "user1",
		Password:       "pass1",
		MTU:            1350,
		Multiplexing:   "MULTIPLEXING_MIDDLE",
		HandshakeMode:  "HANDSHAKE_NO_WAIT",
		TrafficPattern: encoded,
	}
	cfg, err := buildMieruClientConfig(opts, mieruDialer{})
	if err != nil {
		t.Fatalf("buildMieruClientConfig(base64) failed: %v", err)
	}
	if cfg.Profile.GetMtu() != 1350 {
		t.Fatalf("MTU = %d, want 1350", cfg.Profile.GetMtu())
	}
	if cfg.Profile.GetHandshakeMode() != mierupb.HandshakeMode_HANDSHAKE_NO_WAIT {
		t.Fatalf("HandshakeMode = %v, want HANDSHAKE_NO_WAIT", cfg.Profile.GetHandshakeMode())
	}
	frag := cfg.Profile.GetTrafficPattern().GetTcpFragment()
	if frag == nil || !frag.GetEnable() || frag.GetTarget() != mierupb.TCPFragmentTarget_TCP_FRAGMENT_TARGET_FIRST_WRITE ||
		frag.GetMinLen() != 8 || frag.GetMaxLen() != 16 || frag.GetMaxFragments() != 2 || frag.GetMaxSleepMs() != 10 {
		t.Fatalf("unexpected TCPFragment: %+v", frag)
	}

	// 2. JSON TrafficPattern with v3.41.0 TCPFragment fields
	opts.TrafficPattern = `{"tcpFragment":{"enable":true,"maxSleepMs":10,"target":"TCP_FRAGMENT_TARGET_FIRST_WRITE","minLen":8,"maxLen":16,"maxFragments":2}}`
	cfgJSON, err := buildMieruClientConfig(opts, mieruDialer{})
	if err != nil {
		t.Fatalf("buildMieruClientConfig(json) failed: %v", err)
	}
	fragJSON := cfgJSON.Profile.GetTrafficPattern().GetTcpFragment()
	if fragJSON == nil || fragJSON.GetTarget() != mierupb.TCPFragmentTarget_TCP_FRAGMENT_TARGET_FIRST_WRITE || fragJSON.GetMaxFragments() != 2 {
		t.Fatalf("unexpected JSON TCPFragment: %+v", fragJSON)
	}

	// 3. Invalid v3.41.0 TCPFragment (minLen > maxLen) must be rejected
	opts.TrafficPattern = `{"tcpFragment":{"enable":true,"minLen":64,"maxLen":16}}`
	if _, err := buildMieruClientConfig(opts, mieruDialer{}); err == nil {
		t.Fatalf("expected validation error for minLen > maxLen, got nil")
	}
}

func TestMieruUDPAssociateFQDNAndEmptyPayload(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	client := mierucommon.NewUDPAssociateWrapper(
		mierucommon.NewPacketOverStreamTunnel(c1),
		mierucommon.UDPAssociateReadFromFQDN{},
	)
	server := mierucommon.NewUDPAssociateWrapper(
		mierucommon.NewPacketOverStreamTunnel(c2),
		mierucommon.UDPAssociateReadFromFQDN{},
	)

	fqdnAddr := mierumodel.NetAddrSpec{
		AddrSpec: mierumodel.AddrSpec{
			FQDN: "dns.example.com",
			Port: 53,
		},
		Net: "udp",
	}

	errCh := make(chan error, 1)
	go func() {
		_, err := server.WriteTo([]byte("hello-fqdn"), fqdnAddr)
		errCh <- err
	}()
	buf := make([]byte, 256)
	n, addr, err := client.ReadFrom(buf)
	if err != nil {
		t.Fatalf("ReadFrom(fqdn) failed: %v", err)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("WriteTo(fqdn) failed: %v", err)
	}
	if string(buf[:n]) != "hello-fqdn" {
		t.Fatalf("got payload %q, want hello-fqdn", string(buf[:n]))
	}
	sa := M.SocksaddrFromNet(addr)
	if sa.Fqdn != "dns.example.com" || sa.Port != 53 {
		t.Fatalf("got addr %v, want dns.example.com:53", sa)
	}

	// Zero-length UDP datagram (RFC 8085, added in mieru v3.40.0)
	go func() {
		_, err := server.WriteTo([]byte{}, fqdnAddr)
		errCh <- err
	}()
	n, addr, err = client.ReadFrom(buf)
	if err != nil {
		t.Fatalf("ReadFrom(empty) failed: %v", err)
	}
	if err := <-errCh; err != nil {
		t.Fatalf("WriteTo(empty) failed: %v", err)
	}
	if n != 0 {
		t.Fatalf("expected 0 bytes, got %d", n)
	}
	if M.SocksaddrFromNet(addr).String() != "dns.example.com:53" {
		t.Fatalf("got addr %v, want dns.example.com:53", M.SocksaddrFromNet(addr))
	}
}
