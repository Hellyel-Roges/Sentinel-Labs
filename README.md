# 🛡️ Sentinel-Labs

> Laboratório prático de Engenharia de Software e Cibersegurança focado no desenvolvimento de ferramentas de defesa de rede em Golang.

O **Sentinel-Labs** é a fundação (Prequel) da arquitetura SentinelMesh. Este repositório contém três microsserviços independentes que demonstram, na prática, conceitos avançados de redes, redução de *fingerprinting*, hardening de servidores e mitigação de ataques (como DoS/DDoS e força bruta) operando em conjunto.

## ✨ Módulos da Arquitetura

O ecossistema é dividido em 3 componentes principais localizados na pasta `cmd/`:

### 1. 📡 API Server (`cmd/server`)
* **Camada de Atuação:** Camada 7 (HTTP).
* **Função:** Servidor Web e API. Implementa um **Rate Limiter** inteligente (usando Redis) que bloqueia requisições abusivas (Soft Block) antes que sobrecarreguem o backend.
* **Dashboard:** Possui uma interface gráfica (`static/index.html`) alimentada via *Server-Sent Events (SSE)* para monitoramento de IPs bloqueados em tempo real.

### 2. 🧱 Firewall IPS (`cmd/firewall`)
* **Camada de Atuação:** Camada 3 e 4 (Rede e Transporte).
* **Função:** *Intrusion Prevention System (IPS)* operando como um *daemon* (worker). Ele monitora os alertas gerados pela API no Redis e aplica regras de DROP diretamente no **iptables** (Kernel do Linux), isolando o atacante por tempo determinado (Hard Block).

### 3. 🔐 Secure Socket (`cmd/secure-socket`)
* **Camada de Atuação:** Camada 4 (TCP) com Envelopamento TLS.
* **Função:** O Desafio de Hardening. Um socket TCP cru e cego projetado para administração remota segura.
* **Features de Segurança:**
  * **Criptografia TLS:** Impede *sniffing* (ex: `tcpdump`) e inviabiliza *fingerprinting* (NMAP).
  * **Autenticação:** Baseada em Tokens fortes logo no handshake.
  * **Autorização (RBAC):** Níveis de privilégio separados (`Guest` vs `Admin`). Apenas administradores podem acionar comandos sensíveis de rede.
  * **Logs Corporativos (SIEM):** Todo acesso e negação são registrados estruturalmente em formato JSON usando a biblioteca `slog`.

## 🛠️ Tecnologias Utilizadas

* **Linguagem:** Go (Golang)
* **Mensageria/Cache:** Redis
* **Infraestrutura:** Docker e Docker Compose
* **Segurança:** OpenSSL (Geração de Chaves/Certificados), Iptables (Linux Kernel Firewall)
* **Frontend:** HTML5, CSS puro e JavaScript (Vanilla)

## 🚀 Como instalar e usar

### Pré-requisitos
* [Go](https://go.dev/doc/install) instalado.
* [Docker e Docker Compose](https://docs.docker.com/get-docker/) para rodar o Redis.
* Sistema Operacional Linux (necessário para o uso real do `iptables`).
* OpenSSL instalado para geração de certificados.

### 1. Preparando o Ambiente
Clone o repositório e inicie o banco de dados Redis:
```bash
git clone [https://github.com/Hellyel-Roges/Sentinel-Labs.git](https://github.com/Hellyel-Roges/Sentinel-Labs.git)
cd Sentinel-Labs

# Inicia o Redis em background via Docker
docker-compose up -d
```

### 2. Rodando o Sensor (API Web)
Abra um terminal e rode a API (Porta 8080):
```bash
go run ./cmd/server/main.go
```
*Acesse `http://localhost:8080/dashboard` no navegador para ver o monitor do IPS.*

### 3. Rodando o Firewall (IPS)
Em **outro terminal**, inicie o cão de guarda do Firewall (Requer privilégios Root):
```bash
sudo go run ./cmd/firewall/main.go watch
```

### 4. Rodando o Socket Seguro Corporativo
Para rodar o socket, primeiro precisamos gerar a chave criptográfica e o certificado digital na pasta dele:
```bash
cd cmd/secure-socket
openssl req -x509 -newkey rsa:4096 -keyout server.key -out server.crt -days 365 -nodes -subj "/CN=localhost"

# Inicie o servidor seguro (Porta 9090)
go run main.go
```
Para testar a conexão segura como cliente, abra outro terminal e use o OpenSSL:
```bash
openssl s_client -quiet -connect localhost:9090
```
*(Tente logar com `admin_token_123` ou `guest_token_456` para testar o RBAC).*

## ⚠️ Aviso Legal (Disclaimer)
Este é um projeto acadêmico de laboratório. O manuseio de regras de `iptables` afeta diretamente a conectividade do Sistema Operacional hospedeiro. **Execute este código apenas em ambientes de desenvolvimento (VMs ou WSL) e nunca em servidores de produção sem as devidas adaptações.**

---
*Construído como laboratório prático de Hardening e Redes - Desenvolvido em Go.*
```
