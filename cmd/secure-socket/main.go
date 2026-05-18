package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
)

// Banco de dados em memória simulando usuários corporativos (Autenticação e Autorização)
var usersDB = map[string]string{
	"admin_token_123": "admin",
	"guest_token_456": "guest",
}

// Configuração do Log de Auditoria em formato JSON
var auditLog = slog.New(slog.NewJSONHandler(os.Stdout, nil))

func handleConnection(conn net.Conn) {
	defer conn.Close()
	remoteIP := conn.RemoteAddr().String()

	reader := bufio.NewReader(conn)

	// 1. AUTENTICAÇÃO: Pede o token assim que conecta
	conn.Write([]byte("Bem-vindo ao SentinelMesh Secure Socket.\nDigite seu Token: "))
	token, _ := reader.ReadString('\n')
	token = strings.TrimSpace(token)

	// Verifica se o usuário existe
	role, isAuthenticated := usersDB[token]
	if !isAuthenticated {
		// LOG DE AUDITORIA: Falha de segurança
		auditLog.Warn("auditoria_seguranca", "evento", "falha_autenticacao", "ip", remoteIP, "status", "negado")
		conn.Write([]byte("Acesso Negado.\n"))
		return
	}

	// LOG DE AUDITORIA: Login com sucesso
	auditLog.Info("auditoria_seguranca", "evento", "login_sucesso", "ip", remoteIP, "role", role)
	conn.Write([]byte(fmt.Sprintf("Autenticado como [%s]. Digite um comando:\n", role)))

	// Loop escutando comandos TCP
	for {
		conn.Write([]byte("> "))
		cmd, err := reader.ReadString('\n')
		if err != nil {
			auditLog.Info("auditoria_seguranca", "evento", "desconexao", "ip", remoteIP, "role", role)
			return
		}
		cmd = strings.TrimSpace(cmd)

		// 2. AUTORIZAÇÃO: Verifica se o cargo tem permissão para o comando
		switch cmd {
		case "status":
			conn.Write([]byte("Sistema Operacional.\n"))
			auditLog.Info("auditoria_operacao", "evento", "comando_executado", "comando", "status", "usuario", role)

		case "block_ip":
			if role != "admin" {
				conn.Write([]byte("AUTORIZAÇÃO NEGADA: Apenas administradores podem bloquear IPs.\n"))
				auditLog.Warn("auditoria_seguranca", "evento", "tentativa_acesso_indevido", "comando", cmd, "usuario", role, "ip", remoteIP)
				continue
			}
			conn.Write([]byte("Comando Admin executado: Firewall acionado.\n"))
			auditLog.Info("auditoria_operacao", "evento", "comando_executado", "comando", cmd, "usuario", role)

		case "exit":
			return

		default:
			conn.Write([]byte("Comando não reconhecido.\n"))
		}
	}
}

func main() {
	// 3. CRIPTOGRAFIA: Carrega os certificados SSL/TLS
	cert, err := tls.LoadX509KeyPair("server.crt", "server.key")
	if err != nil {
		fmt.Println("Erro ao carregar certificados TLS:", err)
		fmt.Println("Dica: Rode o comando openssl para gerar as chaves primeiro!")
		return
	}

	config := &tls.Config{Certificates: []tls.Certificate{cert}}

	// Inicia um Socket TCP Criptografado na porta 9090
	ln, err := tls.Listen("tcp", ":9090", config)
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	auditLog.Info("sistema_iniciado", "mensagem", "Socket TCP Seguro rodando na porta 9090")

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		// Inicia uma Goroutine para cada conexão
		go handleConnection(conn)
	}
}
