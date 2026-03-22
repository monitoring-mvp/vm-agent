# VM Agent

Agente de monitoramento de infraestrutura escrito em Go, estruturado com arquitetura hexagonal. O processo roda dentro da VM monitorada, coleta métricas locais do sistema operacional e envia snapshots para uma camada de saída configurável.

Na fase atual do MVP, o projeto foi preparado para funcionar **sem backend**. Isso permite validar a coleta, a montagem do payload e o ciclo de execução do agente antes da implementação do backend em NestJS.

---

## Objetivo do projeto

O agente tem as seguintes responsabilidades:

- coletar métricas locais da VM
- montar um snapshot padronizado de monitoramento
- validar os dados coletados
- enviar o snapshot para uma ou mais saídas configuradas
- executar esse fluxo continuamente em intervalo fixo

No MVP atual, as saídas disponíveis são:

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

- coletor com `gopsutil`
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
go run ./cmd/agent
```

Durante a execução, o agente irá:

- coletar métricas da máquina local
- montar um snapshot
- imprimir o snapshot no terminal
- gravar o snapshot em `./tmp/metrics.jsonl`

---

## Como validar o funcionamento sem backend

### 1. Rodar o agente

```bash
go run ./cmd/agent
```

### 2. Verificar a saída no terminal

Você verá os snapshots em JSON sendo impressos.

### 3. Verificar o arquivo local

```bash
tail -f ./tmp/metrics.jsonl
```

Esse arquivo será a evidência de que:

- o scheduler está funcionando
- a coleta está funcionando
- a montagem do snapshot está correta
- o sender local está funcionando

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

Quando o backend NestJS estiver pronto, o agente passará a enviar os snapshots por HTTP.

Nesse momento, basta alterar o `.env`:

```env
ENABLE_HTTP_SENDER=true
ENABLE_STDOUT_SENDER=true
ENABLE_JSONL_SENDER=true
BACKEND_URL=http://localhost:3000/monitoring/metrics
AGENT_TOKEN=dev-token
```

Com isso, o agente continuará permitindo inspeção local ao mesmo tempo em que enviará os dados ao backend.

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

1. validar o agente localmente sem backend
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
- persistência local para inspeção
- preparação para integração HTTP futura

Isso permite evoluir o backend de forma desacoplada, sem bloquear o desenvolvimento do agente.
