# VM Agent

Agente de monitoramento de infraestrutura escrito em Go, estruturado com arquitetura hexagonal. O processo roda dentro da VM monitorada, coleta métricas locais do sistema operacional e disponibiliza snapshots para consumo externo.

Na fase atual do MVP, o projeto foi preparado para funcionar **sem backend centralizado**, mantendo o próprio `vm-agent` como dono da API HTTP/WebSocket local para consumo direto pelo frontend. O histórico recente pode ser persistido em PostgreSQL local para sobreviver a reinicializações do agente.

---

## Objetivo do projeto

O agente tem as seguintes responsabilidades:

- coletar métricas locais da VM
- montar um snapshot padronizado de monitoramento
- validar os dados coletados
- enviar ou disponibilizar o snapshot para uma ou mais saídas configuradas
- executar esse fluxo continuamente em intervalo fixo

No MVP atual, as saídas disponíveis são:

- `api`: expõe os snapshots por HTTP para o frontend
- `stdout`: imprime o JSON no terminal
- `jsonl`: grava os snapshots em arquivo local para inspeção
- `http`: já preparado para uso futuro quando o backend existir

---

## Arquitetura

O projeto segue uma separação inspirada em arquitetura hexagonal:

### Domain

Camada de regras de negócio puras.

Contém:

- entidades de domínio
- value objects
- validações centrais do snapshot

Essa camada não conhece detalhes de infraestrutura como HTTP, filesystem, variáveis de ambiente ou bibliotecas do sistema.

### Application

Camada de casos de uso.

Contém:

- portas de saída (`ports`)
- caso de uso principal de coleta e envio

Aqui fica a orquestração do fluxo:

1. coletar métricas
2. obter metadados da máquina
3. montar snapshot
4. validar
5. enviar

### Adapters

Camada de implementação concreta das portas.

Contém:

- API HTTP local para o frontend
- coletor com `gopsutil`
- repositório local para snapshots e logs
- persistência PostgreSQL local opcional
- sender HTTP
- sender para `stdout`
- sender para `jsonl`
- carregamento de configuração por `.env`
- clock do sistema
- provider de informações da máquina
- scheduler com `time.Ticker`

### Bootstrap

Camada responsável por montar as dependências concretas e iniciar a aplicação.

---

## Estrutura do projeto

```txt
vm-agent/
├─ cmd/
│  └─ agent/
│     └─ main.go
├─ internal/
│  ├─ domain/
│  ├─ application/
│  ├─ adapter/
│  └─ bootstrap/
├─ configs/
│  └─ example.env
├─ go.mod
└─ README.md
```

---

## Tecnologias utilizadas

- Go
- `gopsutil` para coleta de métricas do sistema
- `godotenv` para carregamento do arquivo `.env`
- PostgreSQL 16 para persistência local opcional

---

## Requisitos para desenvolvimento no VS Code

Para escrever e testar esse projeto em Go no VS Code, você precisa de:

### 1. Go instalado na máquina

Verifique com:

```bash
go version
```

### 2. VS Code

### 3. Extensão oficial de Go no VS Code

Extensão recomendada:

- `Go` (publisher: Google)

Ela fornece:

- syntax highlighting
- autocomplete
- navegação entre definições
- integração com `gofmt`
- suporte a testes
- depuração
- execução de `go test`

### 4. Ferramentas auxiliares do ecossistema Go

Depois de instalar a extensão, o próprio VS Code normalmente sugere instalar as ferramentas necessárias. Aceite a instalação.

As principais costumam incluir:

- `gopls`
- `dlv`
- `gofumpt` ou `gofmt`

### 5. Git

Para versionamento do projeto.

---

## Setup inicial do ambiente

### 1. Clonar ou criar o projeto

```bash
mkdir vm-agent
cd vm-agent
```

### 2. Inicializar módulo Go

```bash
go mod init github.com/your-org/vm-agent
```

### 3. Instalar dependências

```bash
go mod tidy
```

### 4. Copiar o arquivo de configuração

```bash
cp configs/example.env .env
```

---

## Arquivo de configuração

Exemplo:

```env
AGENT_ID=cliente-vm-01
ENVIRONMENT=development
AGENT_VERSION=0.1.0
INTERVAL_SECONDS=5

ENABLE_POSTGRES_STORE=true
POSTGRES_URL=postgres://vm_agent:vm_agent@127.0.0.1:5432/vm_agent?sslmode=disable
POSTGRES_RETENTION_DAYS=14

ENABLE_API_SERVER=true
API_ADDR=:8080
API_ALLOWED_ORIGINS=*
SNAPSHOT_HISTORY_LIMIT=120

ENABLE_STDOUT_SENDER=true
ENABLE_JSONL_SENDER=true
JSONL_PATH=./tmp/metrics.jsonl
ENABLE_HTTP_SENDER=false

BACKEND_URL=http://localhost:3000/monitoring/metrics
AGENT_TOKEN=dev-token
```

### Significado das variáveis

- `AGENT_ID`: identificador único do agente
- `ENVIRONMENT`: ambiente da máquina monitorada
- `AGENT_VERSION`: versão atual do agente
- `INTERVAL_SECONDS`: intervalo entre coletas
- `ENABLE_POSTGRES_STORE`: habilita persistência local em PostgreSQL
- `POSTGRES_URL`: string de conexão do PostgreSQL local
- `POSTGRES_RETENTION_DAYS`: janela de retenção local para snapshots e logs
- `ENABLE_API_SERVER`: habilita a API HTTP local do agente
- `API_ADDR`: endereço em que a API escutará, por exemplo `:8080`
- `API_ALLOWED_ORIGINS`: origens permitidas para CORS, separadas por vírgula ou `*`
- `SNAPSHOT_HISTORY_LIMIT`: quantidade máxima de snapshots retornados por leitura local e payloads de overview
- `ENABLE_STDOUT_SENDER`: imprime snapshot no terminal
- `ENABLE_JSONL_SENDER`: grava snapshot em arquivo local
- `JSONL_PATH`: caminho do arquivo `.jsonl`
- `ENABLE_HTTP_SENDER`: habilita envio HTTP futuro
- `BACKEND_URL`: endpoint do backend
- `AGENT_TOKEN`: token de autenticação para o backend

---

## Como executar localmente

Com o `.env` configurado:

```bash
docker compose up -d postgres
```

Depois:

```bash
go run ./cmd/agent
```

Durante a execução, o agente irá:

- coletar métricas da máquina local
- montar um snapshot
- persistir o histórico recente localmente em PostgreSQL quando habilitado
- expor os dados em uma API HTTP local
- imprimir o snapshot no terminal
- gravar o snapshot em `./tmp/metrics.jsonl`

---

## Endpoints para o frontend

Com o agente rodando em `API_ADDR=:8080`, os endpoints disponíveis são:

- `GET /healthz`
- `GET /api/v1/metrics`
- `GET /api/v1/metrics/latest`
- `GET /api/v1/metrics/history?limit=20`
- `GET /api/v1/metrics/ws` (upgrade para WebSocket em tempo real)
- `GET /swagger/`
- `GET /swagger/openapi.json`

Exemplo de retorno de `GET /api/v1/metrics/latest`:

```json
{
  "data": {
    "agentId": "cliente-vm-01",
    "hostname": "vm-local",
    "capturedAt": "2026-04-15T12:00:00Z",
    "cpuUsagePercent": 11.4,
    "memoryUsedBytes": 2147483648,
    "memoryTotalBytes": 4294967296,
    "memoryUsagePercent": 50,
    "diskUsedBytes": 10737418240,
    "diskTotalBytes": 21474836480,
    "diskUsagePercent": 50,
    "networkRxBytes": 123456,
    "networkTxBytes": 654321,
    "uptimeSeconds": 3600
  }
}
```

O parâmetro `limit` é opcional e respeita o valor máximo configurado em `SNAPSHOT_HISTORY_LIMIT`.

---

## Como validar o funcionamento para frontend

### 1. Rodar o agente

```bash
go run ./cmd/agent
```

### 2. Consultar a API local

```bash
curl http://localhost:8080/api/v1/metrics/latest
```

### 3. Consultar histórico

```bash
curl "http://localhost:8080/api/v1/metrics/history?limit=5"
```

### 4. Abrir a documentação Swagger

```bash
xdg-open http://localhost:8080/swagger/
```

Se preferir consumir o contrato diretamente:

```bash
curl http://localhost:8080/swagger/openapi.json
```

### 5. Validar o stream em tempo real

Abra a dashboard ou conecte um cliente WebSocket na rota abaixo:

```text
ws://localhost:8080/api/v1/metrics/ws
```

Cada nova coleta envia um payload com `latest`, `history`, `processes`, `logs` e `health`.

### 6. Verificar o arquivo local opcional

```bash
tail -f ./tmp/metrics.jsonl
```

Com isso, você valida que:

- o scheduler está funcionando
- a coleta está funcionando
- a montagem do snapshot está correta
- a API local está respondendo para o frontend
- a documentação Swagger/OpenAPI está acessível
- os senders locais continuam disponíveis para debug

---

## Como simular o backend localmente

Antes do backend em NestJS existir, você pode testar o sender HTTP com um endpoint fake incluso no repositório.

### 1. Subir o backend fake

```bash
go run ./cmd/fake-backend
```

Por padrão ele escuta em `:3000` e expõe:

```txt
POST /monitoring/metrics
```

### 2. Habilitar HTTP no `.env`

```env
ENABLE_HTTP_SENDER=true
ENABLE_STDOUT_SENDER=true
ENABLE_JSONL_SENDER=true
BACKEND_URL=http://localhost:3000/monitoring/metrics
AGENT_TOKEN=dev-token
```

### 3. Se quiser validar autenticação no fake backend

No terminal onde o backend fake será iniciado:

```bash
export FAKE_BACKEND_TOKEN=dev-token
go run ./cmd/fake-backend
```

### 4. Rodar o agente

```bash
go run ./cmd/agent
```

Você verá os snapshots chegando no terminal do backend fake e, ao mesmo tempo, continuará tendo inspeção local por `stdout` e `jsonl`.

---

## Como compilar o agente

### Compilar para o sistema local

```bash
go build -o vm-agent ./cmd/agent
```

### Compilar para Linux amd64

```bash
GOOS=linux GOARCH=amd64 go build -o vm-agent ./cmd/agent
```

### Compilar para Linux arm64

```bash
GOOS=linux GOARCH=arm64 go build -o vm-agent ./cmd/agent
```

O arquivo gerado (`vm-agent`) é o executável que será instalado na VM monitorada.

---

## Como testar o binário compilado

```bash
chmod +x vm-agent
./vm-agent
```

Esse teste é importante antes de configurar `systemd`.

---

## Fluxo futuro com backend

Quando o backend NestJS estiver pronto, o agente poderá continuar expondo a API local para o frontend e também enviar os snapshots por HTTP.

Nesse momento, basta alterar o `.env`:

```env
ENABLE_HTTP_SENDER=true
ENABLE_STDOUT_SENDER=true
ENABLE_JSONL_SENDER=true
BACKEND_URL=http://localhost:3000/monitoring/metrics
AGENT_TOKEN=dev-token
```

Com isso, o agente continuará permitindo inspeção local, API local para frontend e envio ao backend.

---

## Execução em produção na VM monitorada

O modelo de execução previsto é:

1. compilar o binário
2. transferir o executável para a VM monitorada
3. copiar o arquivo de configuração
4. registrar o agente como serviço Linux via `systemd`
5. iniciar o serviço

Exemplo de unit file:

```ini
[Unit]
Description=VM Monitoring Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/vm-agent
EnvironmentFile=/etc/vm-agent/.env
ExecStart=/opt/vm-agent/vm-agent
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

---

## Comandos úteis no VS Code

### Rodar o projeto

No terminal integrado:

```bash
go run ./cmd/agent
```

### Rodar testes

```bash
go test ./...
```

### Formatar código

```bash
gofmt ./...
```

### Baixar dependências

```bash
go mod tidy
```

### Compilar binário

```bash
go build -o vm-agent ./cmd/agent
```

---

## Próximos passos do projeto

1. validar a integração direta entre agente e frontend
2. validar o binário compilado
3. instalar em uma VM de laboratório
4. criar o endpoint de registro da máquina no backend NestJS
5. criar o endpoint de ingestão de métricas
6. conectar o sender HTTP ao backend real
7. implementar persistência e dashboard

---

## Estado atual do MVP

Neste estágio, o projeto já permite validar o núcleo do agente:

- arquitetura separada
- coleta real da máquina
- execução contínua
- serialização do snapshot
- API local pronta para frontend
- histórico em memória para leitura imediata
- persistência local para inspeção
- preparação para integração HTTP futura

Isso permite evoluir o frontend e o backend de forma desacoplada, sem bloquear a entrega do MVP.
