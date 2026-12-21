package service

import (
	"math"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/scruz84/striker/handlers"
	log "github.com/sirupsen/logrus"
	"golang.org/x/time/rate"
)

// Default limits per client address and minute (openspec api-security "Request rate limits"). A page
// load makes up to about 20 requests and an open page a few per minute, so the general one leaves
// room for a household or an office behind one address; it is there to stop a runaway client.
const (
	defaultRequestsPerMinute = 1200
	defaultLoginsPerMinute   = 10
)

// limiterIdleTime is how long an address that sends nothing is remembered: longer than any limiter
// takes to fill up again, so forgetting it changes nothing.
const limiterIdleTime = 5 * time.Minute

// defaultTrustedProxies are the addresses whose X-Forwarded-For is believed: loopback and the private
// ranges a reverse proxy or Docker network sits in. A client that connects from the internet can't
// claim another address. TRUSTED_PROXIES adds to them.
var defaultTrustedProxies = []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}

// trustedProxies is defaultTrustedProxies plus the comma-separated addresses or CIDR ranges of
// TRUSTED_PROXIES - a CDN's, when requests come through one.
func trustedProxies() []string {
	proxies := append([]string(nil), defaultTrustedProxies...)
	for _, proxy := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			proxies = append(proxies, proxy)
		}
	}
	return proxies
}

// limitFromEnv reads a per-minute limit: the default when unset or not a number, 0 to turn it off.
func limitFromEnv(name string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	limit, err := strconv.Atoi(value)
	if err != nil || limit < 0 {
		log.Warnf("%s=%q is not a number of requests per minute, using %d", name, value, fallback)
		return fallback
	}
	return limit
}

// addressLimiter allows each client address perMinute requests a minute, all of which can come at
// once. In memory, so every --svc process counts on its own.
type addressLimiter struct {
	perMinute int
	now       func() time.Time

	mu        sync.Mutex
	clients   map[string]*limitedClient
	lastSweep time.Time
}

type limitedClient struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func newAddressLimiter(perMinute int) *addressLimiter {
	return &addressLimiter{perMinute: perMinute, now: time.Now, clients: make(map[string]*limitedClient)}
}

// retryAfter takes one request of address and is 0 when it is allowed, otherwise how long to wait.
func (l *addressLimiter) retryAfter(address string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if now.Sub(l.lastSweep) > limiterIdleTime {
		for key, client := range l.clients {
			if now.Sub(client.lastSeen) > limiterIdleTime {
				delete(l.clients, key)
			}
		}
		l.lastSweep = now
	}
	key := limiterKey(address)
	client, ok := l.clients[key]
	if !ok {
		client = &limitedClient{limiter: rate.NewLimiter(rate.Limit(float64(l.perMinute)/60), l.perMinute)}
		l.clients[key] = client
	}
	client.lastSeen = now
	reservation := client.limiter.ReserveN(now, 1)
	delay := reservation.DelayFrom(now)
	if delay > 0 {
		reservation.CancelAt(now)
	}
	return delay
}

// limiterKey groups an IPv6 address by its /64, the smallest block one customer gets.
func limiterKey(address string) string {
	addr, err := netip.ParseAddr(address)
	if err != nil || addr.Unmap().Is4() {
		return address
	}
	prefix, err := addr.WithZone("").Prefix(64)
	if err != nil {
		return address
	}
	return prefix.String()
}

// rateLimitMiddleware answers 429 with Retry-After once a client address goes over perMinute; 0 lets
// everything through.
func rateLimitMiddleware(perMinute int) gin.HandlerFunc {
	if perMinute == 0 {
		return func(c *gin.Context) { c.Next() }
	}
	limiter := newAddressLimiter(perMinute)
	return func(c *gin.Context) {
		if wait := limiter.retryAfter(c.ClientIP()); wait > 0 {
			c.Header("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, handlers.GetError(0, "too many requests"))
			return
		}
		c.Next()
	}
}
