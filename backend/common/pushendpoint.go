package common

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// ErrInvalidPushEndpoint is returned by ValidatePushEndpoint for any URL that is not a real
// browser push service.
var ErrInvalidPushEndpoint = errors.New("invalid push endpoint")

// defaultPushServiceHosts are the push services the browsers themselves hand out endpoints for:
// an exact host ("fcm.googleapis.com") or, with a leading dot, any subdomain of it
// (".push.services.mozilla.com" matches updates.push.services.mozilla.com). Anything else is
// refused - the server POSTs to whatever endpoint is stored, so accepting an arbitrary URL would
// let any signed-in user make it send requests to hosts only it can reach (SSRF).
var defaultPushServiceHosts = []string{
	"fcm.googleapis.com",         // Chrome, Edge, Opera, Brave, Samsung Internet
	".push.services.mozilla.com", // Firefox
	".notify.windows.com",        // legacy Edge/WNS
	".push.apple.com",            // Safari (web.push.apple.com)
}

// PushServiceHosts returns defaultPushServiceHosts plus any extras listed in the comma-separated
// PUSH_ALLOWED_HOSTS environment variable (same syntax: exact host, or ".suffix").
func PushServiceHosts() []string {
	hosts := append([]string{}, defaultPushServiceHosts...)
	for _, candidate := range strings.Split(os.Getenv("PUSH_ALLOWED_HOSTS"), ",") {
		if candidate = strings.ToLower(strings.TrimSpace(candidate)); candidate != "" {
			hosts = append(hosts, candidate)
		}
	}
	return hosts
}

// ValidatePushEndpoint accepts only an https URL on the default port whose host is a known push
// service: no credentials in the URL, no IP literals, no other ports.
func ValidatePushEndpoint(endpoint string) error {
	if len(endpoint) > 2048 {
		return ErrInvalidPushEndpoint
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" {
		return ErrInvalidPushEndpoint
	}
	if port := u.Port(); port != "" && port != "443" {
		return ErrInvalidPushEndpoint
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || net.ParseIP(host) != nil {
		return ErrInvalidPushEndpoint
	}
	for _, allowed := range PushServiceHosts() {
		if host == allowed || (strings.HasPrefix(allowed, ".") && strings.HasSuffix(host, allowed)) {
			return nil
		}
	}
	return ErrInvalidPushEndpoint
}

// validatePushEndpoint is what the notifier checks before every send - a variable only so tests
// can point the notifier at a local httptest server; nothing else reassigns it.
var validatePushEndpoint = ValidatePushEndpoint

// pushHTTPClient is the client used to deliver Web Push messages: bounded in time, and it never
// follows redirects - a push service answering 3xx must not be able to bounce the request to an
// internal address.
var pushHTTPClient = &http.Client{
	Timeout: 15 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}
