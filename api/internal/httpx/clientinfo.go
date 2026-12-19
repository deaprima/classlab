package httpx

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

const maxUserAgentLen = 300

// realIPHeader is overwritten by the reverse proxy, so it is only believed when the peer is a
// trusted proxy.
const realIPHeader = "X-Real-IP"

type ClientInfo struct {
	IP        string
	UserAgent string
}

type clientInfoKey struct{}

func WithClientInfo(trusted []netip.Prefix) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ua := r.UserAgent()
			if len(ua) > maxUserAgentLen {
				ua = ua[:maxUserAgentLen]
			}
			ci := ClientInfo{IP: callerIP(r, trusted), UserAgent: ua}
			ctx := context.WithValue(r.Context(), clientInfoKey{}, ci)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func callerIP(r *http.Request, trusted []netip.Prefix) string {
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		peer = r.RemoteAddr
	}
	if len(trusted) == 0 {
		return peer
	}
	peerAddr, err := netip.ParseAddr(peer)
	if err != nil || !inAny(trusted, peerAddr.Unmap()) {
		return peer
	}
	forwarded, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get(realIPHeader)))
	if err != nil {
		return peer
	}
	return forwarded.Unmap().String()
}

func inAny(prefixes []netip.Prefix, a netip.Addr) bool {
	for _, p := range prefixes {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

func ClientInfoFrom(ctx context.Context) ClientInfo {
	ci, _ := ctx.Value(clientInfoKey{}).(ClientInfo)
	return ci
}
