package main

import (
	"net/http"
	"net/netip"
	"sync"
	"time"
)

// limiter 给每个来源一桶令牌，用一次少一个，随时间匀速补回。只存在内存里。
type limiter struct {
	sync.Mutex
	buckets map[string]*bucket
}
type bucket struct {
	tokens float64
	last   time.Time
}

func (l *limiter) allow(key string, perMinute int, now time.Time) bool {
	l.Lock()
	defer l.Unlock()
	if l.buckets == nil || len(l.buckets) > 20000 {
		fresh := map[string]*bucket{}
		for k, b := range l.buckets {
			if now.Sub(b.last) < time.Minute { // 一分钟没用过的桶已经补满
				fresh[k] = b
			}
		}
		l.buckets = fresh
	}
	size := float64(perMinute)
	b := l.buckets[key]
	if b == nil {
		b = &bucket{tokens: size, last: now}
		l.buckets[key] = b
	}
	b.tokens = min(size, b.tokens+max(0, now.Sub(b.last).Minutes())*size)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// source 是限流用的来源。一个 IPv6 用户通常有整段 /64 地址，所以按段计算。
func (a *app) source(r *http.Request) string {
	ip, err := netip.ParseAddr(a.clientIP(r))
	if err != nil {
		return "unknown"
	}
	if ip = ip.Unmap(); ip.Is6() {
		if p, err := ip.WithZone("").Prefix(64); err == nil {
			return p.String()
		}
	}
	return ip.String()
}
