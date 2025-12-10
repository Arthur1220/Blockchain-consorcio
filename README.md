# 🏦 Consórcio Blockchain - Gestão de Ativos RWA

Uma Prova de Conceito (PoC) robusta para tokenização e transferência segura de cotas de consórcio (Real World Assets), utilizando uma **Arquitetura Híbrida** que une a performance do Web2 com a segurança imutável do Web3.

![Project Status](https://img.shields.io/badge/status-concluído-success)
![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)
![Vue Version](https://img.shields.io/badge/Vue.js-3-4FC08D?logo=vue.js)
![Solidity](https://img.shields.io/badge/Solidity-%5E0.8.0-363636?logo=solidity)

---

## 📋 Sobre o Projeto

O objetivo deste sistema é resolver o problema de **confiança** na transferência de titularidade de consórcios entre pessoas físicas.

Diferente de sistemas puramente blockchain (lentos e caros) ou puramente SQL (auditabilidade fraca), este projeto utiliza um padrão **Dual Write**:
1.  **Off-Chain (PostgreSQL):** Gerencia sessões, dados sensíveis e estado rápido da aplicação.
2.  **On-Chain (Ethereum/Hardhat):** Atua como "Cartório Digital", registrando a propriedade e as transferências de forma imutável.

### ✨ Funcionalidades Principais
* **Identidade Custodial:** Geração automática de carteiras baseada no e-mail (UX transparente).
* **Máquina de Estados de Venda:** Fluxo seguro em 3 etapas (Proposta -> Pagamento -> Transferência na Chain).
* **Auditoria Financeira:** Extrato detalhado de custos de Gás (ETH) convertidos para BRL em tempo real.
* **Cancelamento Seguro:** Permite abortar negociações antes da gravação na blockchain.
* **Interface Reativa:** Frontend Vue.js modularizado e limpo (CSS Puro).

---

## 🏗️ Arquitetura do Sistema

O projeto é um Monorepo dividido em três camadas independentes:

```text
/
├── backend/              # API Rest em Go (Gin + GORM + Go-Ethereum)
│   └── "O Cérebro": Orquestra o Banco de Dados e assina transações na Blockchain.
│
├── frontend/             # SPA em Vue.js (Vite)
│   └── "A Face": Interface do usuário para gestão de ativos e auditoria.
│
└── consorcio-blockchain/ # Smart Contracts (Hardhat + Solidity)
    └── "O Cartório": Contrato inteligente que armazena a verdade imutável.
```

-----

## 🚀 Guia de Início Rápido (Como Rodar)

Para rodar o sistema completo, você precisará de 3 terminais abertos. Siga a ordem abaixo rigorosamente.

### Pré-requisitos

  * Docker & Docker Compose
  * Node.js (v18+)
  * Go (v1.21+)

### Passo 1: Infraestrutura (Blockchain & DB)

Primeiro, precisamos da Blockchain local rodando e do Banco de Dados.

```bash
# Terminal 1: Subir a Blockchain Local
cd consorcio-blockchain
npm install
npx hardhat node
# (Copie o endereço do contrato deployado e uma Private Key para o .env do backend)
```

```bash
# Terminal 2: Subir o Banco de Dados (Postgres)
cd backend
docker compose up -d
```

### Passo 2: Backend (API)

Com a infraestrutura pronta, suba a API. Certifique-se de configurar o arquivo `.env` na pasta `backend/`.

```bash
# Terminal 2 (Mesmo do Docker): Rodar a API
cd backend
go mod tidy
go run cmd/api/main.go
```

*A API estará online em: `http://localhost:8080/api/v1`*

### Passo 3: Frontend (Web)

Por fim, inicie a interface visual.

```bash
# Terminal 3: Rodar o Frontend
cd frontend
npm install
npm run dev
```

*Acesse no navegador: `http://localhost:5173`*

-----

## 🧪 Testando o Fluxo (Cenário Feliz)

1.  **Vendedor:** Acesse o Frontend, crie uma conta e registre um novo Consórcio.
2.  **Comprador:** Abra uma aba anônima, crie outra conta e copie seu ID (UUID).
3.  **Venda:** Volte no Vendedor, clique em "Vender", cole o ID do comprador e inicie.
4.  **Pagamento:** No painel do Comprador, clique em "Confirmar Pagamento".
5.  **Blockchain:** No painel do Vendedor, clique em "Liberar".
      * *Neste momento, a mágica acontece: O backend assina a transação, paga o gás e transfere a propriedade na Blockchain.*
6.  **Auditoria:** Acesse o menu "Extrato" para ver o custo da operação e o hash da transação.

-----

## 🛠️ Tecnologias Detalhadas

| Camada | Tecnologia | Destaque |
| :--- | :--- | :--- |
| **Backend** | **Go (Golang)** | Concorrência, Tipagem Forte, Graceful Shutdown |
| **Framework** | **Gin Gonic** | Performance HTTP e Middlewares |
| **DB** | **PostgreSQL** | Relacionamentos e Integridade ACID |
| **Web3 Lib** | **Go-Ethereum** | Bindings nativos (Abigen) para Solidity |
| **Frontend** | **Vue.js 3** | Composition API, Reatividade |
| **Estilo** | **Vanilla CSS** | Variáveis CSS, Clean Code (Sem frameworks pesados) |
| **Smart Contract**| **Solidity** | OpenZeppelin, Hardhat Environment |

-----

## 📄 Licença

Este projeto é uma Prova de Conceito (PoC) para fins educacionais e de portfólio.

```
```