package relay

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"github.com/rs/zerolog/log"
)

// warn records a config warning. Every warning initConfig finds goes
// through here rather than straight to the log, so configWarnings can list
// it in --check --json's "warnings" and the relay logs it once at startup.
func (c *RelayConfig) warn(msg string) {
	c.warnings = append(c.warnings, msg)
}

// configWarnings are all the warnings c deserves: the ones initConfig
// recorded, then those derived from the whole config. Never nil.
func (c *RelayConfig) configWarnings() []string {
	warnings := append([]string{}, c.warnings...)
	warnings = append(warnings, c.limitsWarnings()...)
	if c.loopbackProxyUncounted() {
		warnings = append(warnings, loopbackProxyWarning)
	}
	if w := c.noURLAuthWarning(); w != "" {
		warnings = append(warnings, w)
	}
	return warnings
}

// noURLAuthWarning is the warning for a relay with no nip11.url, or "" when
// none is due. NIP-42 AUTH checks a client's "relay" tag against nip11.url,
// so without one every AUTH fails and whatever is served only to an
// authenticated reader is served to no one. auth_required and huddles
// already refuse to start without a URL; this covers what still runs.
//
// It is due whenever nip11.url is empty: NIP-70 protected publishes (incl.
// NIP-43 joins) and NIP-43 invite requests need AUTH whatever else is
// configured, and recipient-only kinds (the default, [1059]) are named when on.
func (c *RelayConfig) noURLAuthWarning() string {
	if c.Nip11.URL != "" {
		return ""
	}
	// Always: NIP-70 protected publishes (incl. NIP-43 joins) and NIP-43 invite requests need AUTH
	// whatever else is configured, so an empty url is never harmless.
	kinds := c.recipientOnlyKinds()
	var b strings.Builder
	b.WriteString("nip11.url is not set, so every NIP-42 AUTH fails (a client's relay tag is checked against nip11.url): ")
	if len(kinds) > 0 {
		fmt.Fprintf(&b, "recipient-only kinds %s", formatKinds(kinds))
		if slices.Contains(kinds, 1059) {
			b.WriteString(" (NIP-59 gift wraps: NIP-17 DMs, Cash Pocket)")
		}
		b.WriteString(" are unreadable even by their recipient, and ")
	}
	b.WriteString("private NIP-29 groups, NIP-70 protected events (including NIP-43 joins) and NIP-43 invite requests do not work. ")
	b.WriteString("Set nip11.url to the URL clients dial (e.g. wss://relay.example.com)")
	if len(kinds) > 0 {
		b.WriteString(", or set recipientOnlyKinds: [] to serve gift wraps to anyone")
	}
	return b.String()
}

// formatKinds writes kinds as [1059, 4].
func formatKinds(kinds []int) string {
	parts := make([]string, len(kinds))
	for i, k := range kinds {
		parts[i] = strconv.Itoa(k)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// logConfigWarnings logs each of c's warnings once and returns them.
func (c *RelayConfig) logConfigWarnings() []string {
	warnings := c.configWarnings()
	for _, w := range warnings {
		log.Warn().Msg(w)
	}
	return warnings
}

// portIgnoredWarning is the warning for a port that listen overrides.
const portIgnoredWarning = "port is ignored: listen sets the relay's address"

// powStrictWithoutMinWarning is the warning for pow.strict with no minimum.
const powStrictWithoutMinWarning = "pow.strict is true but pow.min is 0 -- there is no difficulty requirement to enforce"

// loopbackProxyWarning is the warning for per-IP limits on a relay bound to
// loopback whose proxy isn't trusted.
const loopbackProxyWarning = "listen is on loopback, so clients probably arrive through a local proxy: add it to limits.trustedProxies or every client shares one per-IP limit"

// loopbackProxyUncounted reports whether c binds a loopback address, limits
// per IP, and trusts no loopback proxy: then a local reverse proxy is every
// client's IP, and they all share one per-IP bucket. listen: localhost
// binds 127.0.0.1 only (Go listens on one address of a hostname, IPv4
// first), so trusting ::1 alone does not count for it.
func (c *RelayConfig) loopbackProxyUncounted() bool {
	l := c.Limits
	if l == nil || !l.perIPSet() || c.Listen == "" {
		return false
	}
	host, _, err := splitListen(c.Listen)
	if err != nil {
		return false
	}
	var loopback netip.Addr
	if strings.EqualFold(host, "localhost") {
		loopback = netip.MustParseAddr("127.0.0.1")
	} else if addr, err := netip.ParseAddr(host); err == nil && addr.Unmap().IsLoopback() {
		loopback = addr.Unmap().WithZone("")
	} else {
		return false
	}
	for _, p := range l.TrustedProxies {
		prefix, err := parseTrustedProxy(p)
		if err == nil && prefix.Contains(loopback) {
			return false
		}
	}
	return true
}

// parseTrustedProxy reads a limits.trustedProxies entry the way nmilat's
// rate limiter does (ratelimit.parsePrefix, unexported): trimmed, without a
// zone, and unmapped, so "::ffff:127.0.0.0/104" is 127.0.0.0/8.
func parseTrustedProxy(s string) (netip.Prefix, error) {
	s = strings.TrimSpace(s)
	addr, bits, hasBits := strings.Cut(s, "/")
	if host, _, zoned := strings.Cut(addr, "%"); zoned {
		addr = host
	}
	a, err := netip.ParseAddr(addr)
	if err != nil {
		return netip.Prefix{}, err
	}
	if !hasBits {
		a = a.Unmap()
		return netip.PrefixFrom(a, a.BitLen()), nil
	}
	p, err := netip.ParsePrefix(addr + "/" + bits)
	if err != nil {
		return netip.Prefix{}, err
	}
	if a.Is4In6() {
		if p.Bits() < 96 {
			return netip.Prefix{}, errors.New("an IPv4-mapped prefix needs at least 96 bits")
		}
		p = netip.PrefixFrom(a.Unmap(), p.Bits()-96)
	}
	return p.Masked(), nil
}

// perIPSet reports whether l limits anything per IP.
func (l *LimitsConfig) perIPSet() bool {
	return l.Events.PerIP.Events > 0 || l.Reads.PerIP.Events > 0 || l.HTTP.PerIP.Events > 0 ||
		l.Blossom.Uploads.PerIP.Events > 0 || l.Blossom.Downloads.PerIP.Events > 0 || l.ConnectionsPerIP > 0
}
