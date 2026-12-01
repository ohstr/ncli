package relay

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every config warning, the ones initConfig finds while checking and the
// ones derived from the whole config, comes out of configWarnings, which is
// what --check --json lists and startup logs.
func TestConfigWarnings_Collected(t *testing.T) {
	require.NoError(t, loadRelayEnvConfig(t, envRelayYAML+"port: 6000\nlisten: 127.0.0.1:7000\npow:\n  strict: true\n"))
	assert.Equal(t, []string{powStrictWithoutMinWarning, portIgnoredWarning, noLimitsWarning, config.noURLAuthWarning()}, config.configWarnings())

	// Loading again starts over rather than piling up the earlier ones.
	require.NoError(t, loadRelayEnvConfig(t, strings.Replace(envRelayYAML, "nip11:\n", "nip11:\n  url: wss://relay.example.com\n", 1)+"listen: 127.0.0.1:7000\nport: 7000\nlimits:\n  connectionsPerIP: 5\n  trustedProxies: [127.0.0.1]\n"))
	assert.Equal(t, []string{}, config.configWarnings(), "a port equal to listen's is not ignored")
}

func TestConfigWarnings_LoopbackProxy(t *testing.T) {
	perIP := LimitConfig{PerIP: RateConfig{Events: 5, Per: "1m"}}
	for name, c := range map[string]struct {
		listen string
		limits LimitsConfig
		want   bool
	}{
		"127.0.0.1, per-IP events":            {"127.0.0.1:7000", LimitsConfig{Events: perIP}, true},
		"::1, per-IP reads":                   {"[::1]:7000", LimitsConfig{Reads: perIP}, true},
		"localhost, connectionsPerIP":         {"localhost:7000", LimitsConfig{ConnectionsPerIP: 3}, true},
		"127.0.0.2, blossom downloads per IP": {"127.0.0.2:7000", LimitsConfig{Blossom: BlossomLimitConfig{Downloads: perIP}}, true},
		"loopback trusted by IP":              {"127.0.0.1:7000", LimitsConfig{HTTP: perIP, TrustedProxies: []string{"127.0.0.1"}}, false},
		"loopback trusted by CIDR":            {"127.0.0.1:7000", LimitsConfig{HTTP: perIP, TrustedProxies: []string{"127.0.0.0/8"}}, false},
		"::1 trusted":                         {"[::1]:7000", LimitsConfig{HTTP: perIP, TrustedProxies: []string{"::1"}}, false},
		"localhost, ::1 trusted":              {"localhost:7000", LimitsConfig{HTTP: perIP, TrustedProxies: []string{"::1"}}, true},
		"localhost, 127.0.0.1 trusted":        {"localhost:7000", LimitsConfig{HTTP: perIP, TrustedProxies: []string{"127.0.0.1"}}, false},
		"mapped loopback CIDR trusted":        {"127.0.0.1:7000", LimitsConfig{HTTP: perIP, TrustedProxies: []string{"::ffff:127.0.0.0/104"}}, false},
		"mapped loopback IP trusted":          {"127.0.0.1:7000", LimitsConfig{HTTP: perIP, TrustedProxies: []string{" ::ffff:127.0.0.1 "}}, false},
		"zoned ::1 trusted":                   {"[::1]:7000", LimitsConfig{HTTP: perIP, TrustedProxies: []string{"::1%lo"}}, false},
		"other proxy trusted":                 {"127.0.0.1:7000", LimitsConfig{HTTP: perIP, TrustedProxies: []string{"10.0.0.0/8"}}, true},
		"::1 bound, only 127.0.0.1 trusted":   {"[::1]:7000", LimitsConfig{HTTP: perIP, TrustedProxies: []string{"127.0.0.1"}}, true},
		"per-pubkey only":                     {"127.0.0.1:7000", LimitsConfig{Events: LimitConfig{PerPubkey: RateConfig{Events: 5, Per: "1m"}}}, false},
		"public address":                      {"10.0.0.5:7000", LimitsConfig{Events: perIP}, false},
		"every interface":                     {":7000", LimitsConfig{Events: perIP}, false},
		"no listen":                           {"", LimitsConfig{Events: perIP}, false},
	} {
		t.Run(name, func(t *testing.T) {
			limits := c.limits
			cfg := &RelayConfig{Listen: c.listen, Limits: &limits}
			assert.Equal(t, c.want, cfg.loopbackProxyUncounted())
			assert.Equal(t, c.want, hasWarning(cfg.configWarnings(), loopbackProxyWarning))
		})
	}
	assert.False(t, (&RelayConfig{Listen: "127.0.0.1:7000"}).loopbackProxyUncounted(), "no limits block")
}

// With no nip11.url every NIP-42 AUTH fails, so the relay always warns, naming
// what stops working and how to fix it: NIP-70 protected publishes and NIP-43
// invite requests need AUTH whatever else is configured.
func TestConfigWarnings_NoURLAuth(t *testing.T) {
	const giftWraps = "recipient-only kinds [1059] (NIP-59 gift wraps: NIP-17 DMs, Cash Pocket) are unreadable even by their recipient"
	const gated = "private NIP-29 groups, NIP-70 protected events (including NIP-43 joins) and NIP-43 invite requests do not work"
	const fixURL = "Set nip11.url to the URL clients dial"
	const fixKinds = "or set recipientOnlyKinds: [] to serve gift wraps to anyone"
	for name, c := range map[string]struct {
		yaml    string
		want    bool
		contain []string
		omit    []string
	}{
		"default kinds, no url": {
			yaml: "", want: true,
			contain: []string{"nip11.url is not set, so every NIP-42 AUTH fails", giftWraps, gated, fixURL, fixKinds},
		},
		"url set": {yaml: "url: wss://relay.example.com\n", want: false},
		"no recipient-only kinds: still warns (NIP-70, NIP-43)": {
			yaml: "recipientOnlyKinds: []\n", want: true,
			contain: []string{gated, fixURL},
			omit:    []string{"recipient-only kinds", fixKinds},
		},
		"other recipient-only kinds": {
			yaml: "recipientOnlyKinds: [4, 1059]\n", want: true,
			contain: []string{"recipient-only kinds [4, 1059] (NIP-59 gift wraps", fixKinds},
		},
		"recipient-only kinds without gift wraps": {
			yaml: "recipientOnlyKinds: [4]\n", want: true,
			contain: []string{"recipient-only kinds [4] are unreadable", fixKinds},
			omit:    []string{"NIP-59"},
		},
		"no recipient-only kinds, groups block": {
			yaml: "recipientOnlyKinds: []\ngroups:\n  moderationLog: true\n", want: true,
			contain: []string{gated, fixURL},
			omit:    []string{"recipient-only kinds", fixKinds},
		},
	} {
		t.Run(name, func(t *testing.T) {
			body := envRelayYAML + c.yaml
			if strings.HasPrefix(c.yaml, "url:") {
				body = strings.Replace(envRelayYAML, "nip11:\n", "nip11:\n  "+c.yaml, 1)
			}
			require.NoError(t, loadRelayEnvConfig(t, body))
			w := config.noURLAuthWarning()
			assert.Equal(t, c.want, w != "", "warning: %q", w)
			assert.Equal(t, c.want, hasWarning(config.configWarnings(), w) && w != "", "listed in configWarnings (what --check --json reports and startup logs)")
			for _, s := range c.contain {
				assert.Contains(t, w, s)
			}
			for _, s := range c.omit {
				assert.NotContains(t, w, s)
			}
		})
	}

	// Membership needs nip11.privkey; checked on the struct instead.
	cfg := &RelayConfig{RecipientOnlyKinds: []int{}, Membership: &MembershipConfig{Enabled: true}}
	assert.Contains(t, cfg.noURLAuthWarning(), gated, "membership.enabled")
	cfg.Membership.Enabled = false
	assert.Contains(t, cfg.noURLAuthWarning(), gated, "membership disabled: still warns (NIP-70, NIP-43)")
	cfg.Nip11.URL = "wss://relay.example.com"
	assert.Empty(t, cfg.noURLAuthWarning(), "url set")
}

func hasWarning(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
