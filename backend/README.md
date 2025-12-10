# Consortium API (Go)

Este diretório contém o Backend da aplicação, escrito em **Go (Golang)**.
Ele atua como uma **API Centralizada (Custodial)** que interage com a Blockchain (Ethereum/EVM) em nome dos usuários, abstraindo a complexidade de chaves privadas e Gas Fees.

## 📋 Arquitetura Híbrida & Fluxo Financeiro

O sistema utiliza um padrão de **"Dual Write"** com uma **Máquina de Estados** robusta:

1.  **PostgreSQL (Off-chain):** Fonte da verdade para dados rápidos, logins, status de negociação e histórico financeiro.
2.  **Blockchain (On-chain):** Cartório imutável. Armazena apenas hashes de propriedade e auditoria.
3.  **Fluxo de Venda em 3 Etapas:**
    * **Início:** Vendedor propõe a venda (Status: `WAITING_PAYMENT`).
    * **Pagamento:** Comprador confirma pagamento Off-chain (Status: `WAITING_CONFIRMATION`).
    * **Finalização:** Vendedor libera o bem. Só aqui a Blockchain é acionada (Status: `TRANSFERRED`).

### Tecnologias
- **Linguagem:** Go (Golang) 1.21+
- **Web:** Gin Gonic (Rotas RESTful `/api/v1`)
- **ORM:** GORM (PostgreSQL)
- **Segurança:** Bcrypt (Hash de senhas)
- **Blockchain:** `go-ethereum` (Cliente RPC)
- **Config:** `godotenv` (Variáveis de Ambiente)

---

## 🚀 Configuração e Instalação

### 1. Pré-requisitos
- Go instalado
- Docker & Docker Compose (para o Postgres)
- Nó Ethereum local (Hardhat rodando na porta 8545)

### 2. Configuração de Ambiente (.env)
Crie um arquivo `.env` na raiz `backend/` com as seguintes chaves:

```env
PORT=8080
DATABASE_URL="host=localhost user=admin password=password123 dbname=consorcio_db port=5433 sslmode=disable"
BLOCKCHAIN_NODE_URL="[http://127.0.0.1:8545](http://127.0.0.1:8545)"
BLOCKCHAIN_CONTRACT_ADDRESS="0x..." # Endereço do deploy do contrato
BLOCKCHAIN_PRIVATE_KEY="ac09..."    # Chave privada do Admin (sem 0x)
```

### 3\. Executar a API

```bash
# 1. Subir o Banco
docker compose up -d

# 2. Baixar dependências
go mod tidy

# 3. Rodar o servidor
go run cmd/api/main.go
```

*A API estará rodando em `http://localhost:8080/api/v1`*

-----

## 📚 Documentação da API (v1)

### 1\. Autenticação & Usuários

#### Criar Conta

Gera identidade, hash de senha e carteira virtual.

  - **POST** `/users`

<!-- end list -->

```json
{ "name": "Ana", "email": "ana@test.com", "password": "123" }
```

#### Login

Retorna os dados do usuário (o Frontend deve armazenar o ID).

  - **POST** `/users/login`

<!-- end list -->

```json
{ "email": "ana@test.com", "password": "123" }
```

#### Perfil Público (Para Venda)

Busca dados seguros de um usuário pelo ID.

  - **GET** `/users/:id/profile`

-----

### 2\. Gestão de Ativos (Consórcios)

#### Criar Novo Consórcio

Registra no banco, envia para a Blockchain e calcula o custo de Gás.

  - **POST** `/consortium`

<!-- end list -->

```json
{ "user_id": "uuid...", "title": "Carta Contemplada", "description": "...", "value": 50000 }
```

#### Meus Ativos

  - **GET** `/users/:id/consortiums`

#### Propostas de Compra Recebidas

Lista itens onde o usuário é o comprador alvo.

  - **GET** `/users/:id/offers`

-----

### 3\. Fluxo de Transferência (Máquina de Estados)

> **Nota:** Todas as rotas abaixo exigem o Header `X-User-ID` para validar quem está clicando.

#### Passo 1: Iniciar Venda (Vendedor)

Define o comprador e trava o ativo.

  - **POST** `/consortium/:id/start-transfer`

<!-- end list -->

```json
{ "buyer_id": "uuid-comprador" }
```

#### Passo 2: Confirmar Pagamento (Comprador)

Sinaliza que o pagamento real (Pix/TED) foi feito.

  - **POST** `/consortium/:id/confirm-payment`

#### Passo 3: Finalizar e Liberar (Vendedor)

**Ação Crítica:** Envia transação para a Blockchain, paga o Gás e transfere a propriedade.

  - **POST** `/consortium/:id/finalize`

#### Cancelar Venda (Vendedor)

Permite abortar a venda antes da finalização na blockchain.

  - **POST** `/consortium/:id/cancel`

-----

### 4\. Transparência Financeira e Auditoria

#### Extrato de Custos (Blockchain Statement)

Retorna o histórico de todas as operações e quanto custaram (Gás em ETH).

  - **GET** `/users/:id/transactions`

#### Checagem de Integridade

Compara Banco SQL vs Blockchain.

  - **GET** `/consortium/:id/audit`

-----

## 🧪 Como Rodar os Testes

O projeto possui testes de integração que simulam o fluxo de negócio completo:

```bash
go test -v ./internal/services/
```

**Cenários Cobertos:**

1.  Cadastro e Login com senha.
2.  Registro na Blockchain.
3.  Fluxo de Venda (Início -\> Pagamento -\> Finalização).
4.  Auditoria de Integridade.
5.  Cálculo de Custos.
6.  Cancelamento de Venda.

-----

## 📂 Estrutura do Projeto (Modular)

```text
consorcio-api/
├── cmd/api/main.go           # Entrypoint e Configuração de Servidor
├── internal/
│   ├── api/routes/           # Definição de Rotas e Grupos (V1)
│   ├── blockchain/           # Cliente Ethereum, Cálculo de Custos e ABI
│   ├── config/               # Leitura de .env
│   ├── db/                   # Conexão Postgres e AutoMigrate
│   ├── handlers/             # Controllers HTTP (User, Consortium, Audit)
│   ├── models/               # Structs: User, Consortium, TransactionHistory
│   ├── repository/           # Acesso a Dados (Queries GORM separadas por domínio)
│   └── services/             # Regras de Negócio, Máquina de Estados e Criptografia
├── contract/                 # Bindings Go gerados pelo Abigen
└── docker-compose.yaml       # Infraestrutura DB
```

```
```