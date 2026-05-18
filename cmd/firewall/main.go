package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ctx = context.Background()
	rdb *redis.Client
)

func init() {
	rdb = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}

func blockIP(ip string) {
	exec.Command("iptables", "-A", "INPUT", "-s", ip, "-p", "tcp", "--dport", "8080", "-j", "DROP").Run()
}

func unblockIP(ip string) {
	exec.Command("iptables", "-D", "INPUT", "-s", ip, "-p", "tcp", "--dport", "8080", "-j", "DROP").Run()
	rdb.Del(ctx, "banned:"+ip)
}

func watchMode() {
	fmt.Println("SentinelMesh IPS Ativado. Monitorando tráfego em tempo real...")

	for {
		keys, _ := rdb.Keys(ctx, "traffic:*").Result()

		for _, key := range keys {
			val, _ := rdb.Get(ctx, key).Result()
			count, _ := strconv.Atoi(val)
			ip := strings.TrimPrefix(key, "traffic:")

			// REGRA DO IPS: 100 requisições em 2 segundos
			if count >= 100 {
				bannedKey := "banned:" + ip
				// Verifica se já não está banido para não duplicar regras
				if exists, _ := rdb.Exists(ctx, bannedKey).Result(); exists == 0 {

					fmt.Printf("\nANOMALIA DETECTADA! %d requisições em 2s do IP %s\n", count, ip)
					fmt.Printf("Acionando iptables... Aplicando DROP por 720 segundos.\n")

					// 1. Bloqueia no Kernel
					blockIP(ip)

					// 2. Registra a punição no Redis (congelando o último count)
					rdb.Set(ctx, bannedKey, count, 720*time.Second)

					// 3. Agenda a libertação (Thread em segundo plano)
					go func(bannedIP string) {
						time.Sleep(720 * time.Second)
						unblockIP(bannedIP)
						fmt.Printf("\nTempo expirado. IP %s liberado do iptables.\n", bannedIP)
					}(ip)
				}
			}
		}
		time.Sleep(50 * time.Millisecond) // O cão de guarda agora fareja 20 vezes por segundo
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: sudo go run ./cmd/firewall/main.go [watch | unblock <ip>]")
		return
	}

	action := os.Args[1]

	if action == "watch" {
		watchMode()
	} else if action == "unblock" && len(os.Args) == 3 {
		ip := os.Args[2]
		unblockIP(ip)
		fmt.Printf("IP %s forçadamente liberado.\n", ip)
	} else {
		fmt.Println("Comando inválido.")
	}
}
