# Consortium Blockchain Core (Hardhat)

Este diretório contém a lógica dos Smart Contracts (Solidity) para a PoC do Sistema de Transferência de Consórcios. O projeto utiliza **Hardhat** para desenvolvimento, testes e deploy.

## 📋 Estrutura do Contrato (`ConsortiumRegistry.sol`)

O contrato funciona como um cartório digital centralizado.
- **Identificadores:** Utiliza UUID v4 convertidos para `bytes16` (economia de gás).
- **Privacidade:** Armazena apenas **Hashes** dos dados sensíveis, não os dados em si (LGPD Friendly).
- **Segurança:** Utiliza o padrão `Ownable`, permitindo que apenas a carteira do Backend (Go) registre ou transfira consórcios.
- **Auditoria:** Mantém um histórico imutável de todas as transferências.

## 🚀 Configuração Inicial

Certifique-se de ter o Node.js (v18+) instalado.

```bash
# Instalar dependências
npm install
```

## 🛠 Comandos Principais

### 1\. Compilar o Contrato

Verifica erros de sintaxe e gera os artefatos na pasta `artifacts/`.

```bash
npx hardhat compile
```

### 2\. Rodar Testes

Executa os testes unitários definidos em `test/ConsortiumRegistry.test.js`.

```bash
npx hardhat test
```

### 3\. Subir Blockchain Local

Inicia uma rede Ethereum local para desenvolvimento (mantém o terminal travado).

```bash
npx hardhat node
```

### 4\. Fazer Deploy (Localhost)

Com a rede local rodando (passo 3), abra outro terminal e execute:

```bash
npx hardhat ignition deploy ./ignition/modules/ConsortiumModule.js --network localhost
```

> **Nota:** Copie o endereço do contrato gerado (ex: `0x5Fb...`) para configurar no Backend.

### 5\. Extrair ABI e Bytecode

Necessário para gerar a integração com o Go. Este comando roda o script `extract_abi.js` e cria os arquivos `.abi` e `.bin` na raiz.

```bash
node extract_abi.js
```

## 📂 Estrutura de Pastas

  - `contracts/`: Código fonte Solidity.
  - `test/`: Testes automatizados em JS/TS.
  - `ignition/modules/`: Scripts de deploy (substituto dos antigos scripts de deploy).
  - `artifacts/`: Resultado da compilação (não editar manualmente).
