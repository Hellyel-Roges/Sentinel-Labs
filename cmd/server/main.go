package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

//go:embed static/*
var staticFiles embed.FS

var (
	ctx    = context.Background()
	rdb    *redis.Client
	logger *slog.Logger
)

type Stat struct {
	IP       string `json:"ip"`
	Count    int    `json:"count"`
	TTL      string `json:"ttl"`
	IsBanned bool   `json:"is_banned"`
}

func init() {
	logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
	rdb = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}

func getClientIP(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

func getStats() []Stat {
	ipMap := make(map[string]*Stat)

	// 1. Busca tráfego ativo (janela de 2s)
	tKeys, _ := rdb.Keys(ctx, "traffic:*").Result()
	for _, k := range tKeys {
		ip := strings.TrimPrefix(k, "traffic:")
		val, _ := rdb.Get(ctx, k).Result()
		c, _ := strconv.Atoi(val)
		ipMap[ip] = &Stat{IP: ip, Count: c, TTL: "-"}
	}

	// 2. Busca IPs na "Prisão" do Firewall (janela de 720s)
	bKeys, _ := rdb.Keys(ctx, "banned:*").Result()
	for _, k := range bKeys {
		ip := strings.TrimPrefix(k, "banned:")
		frozenCountStr, _ := rdb.Get(ctx, k).Result()
		c, _ := strconv.Atoi(frozenCountStr)
		ttl, _ := rdb.TTL(ctx, k).Result()

		if stat, exists := ipMap[ip]; exists {
			stat.Count = c
			stat.IsBanned = true
			stat.TTL = fmt.Sprintf("%.0fs", ttl.Seconds())
		} else {
			ipMap[ip] = &Stat{IP: ip, Count: c, IsBanned: true, TTL: fmt.Sprintf("%.0fs", ttl.Seconds())}
		}
	}

	var stats []Stat
	for _, s := range ipMap {
		stats = append(stats, *s)
	}
	return stats
}

func SentinelSensorMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/favicon.ico" || r.URL.Path == "/dashboard" || r.URL.Path == "/events" {
			next.ServeHTTP(w, r)
			return
		}

		ip := getClientIP(r)
		key := fmt.Sprintf("traffic:%s", ip)

		// 1. Lê o estado atual ANTES de somar
		val, _ := rdb.Get(ctx, key).Result()
		currentCount, _ := strconv.Atoi(val)

		// 2. SOFT BLOCK: Se já bateu 100, para de contar no Redis e rejeita na hora
		if currentCount >= 100 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}

		// 3. Se ainda está abaixo de 100, incrementa normalmente
		count, _ := rdb.Incr(ctx, key).Result()
		if count == 1 {
			rdb.Expire(ctx, key, 2*time.Second)
		}

		next.ServeHTTP(w, r)
	})
}

func eventsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	for {
		stats := getStats()
		data, _ := json.Marshal(stats)
		fmt.Fprintf(w, "data: %s\n\n", string(data))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("Sentinel API Normal")) })
	mux.HandleFunc("/dashboard", func(w http.ResponseWriter, r *http.Request) {
		htmlData, _ := staticFiles.ReadFile("static/index.html")
		w.Write(htmlData)
	})
	mux.HandleFunc("/events", eventsHandler)

	logger.Info("Servidor Iniciado", "porta", "8080")
	http.ListenAndServe(":8080", SentinelSensorMiddleware(mux))
}
