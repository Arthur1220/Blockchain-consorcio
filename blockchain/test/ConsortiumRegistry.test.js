const { expect } = require("chai");
const { ethers } = require("hardhat");
const { anyValue } = require("@nomicfoundation/hardhat-chai-matchers/withArgs");

describe("ConsortiumRegistry", function () {
  let registry;
  let owner;
  let otherAccount;

  // Mocks de dados (Simulando UUIDs e Hashes)
  // UUID (16 bytes) simulado em Hex
  const CONSORTIUM_ID_1 = "0x11111111111111111111111111111111"; 
  const CONSORTIUM_ID_2 = "0x22222222222222222222222222222222";
  
  // Hashes SHA256 (32 bytes) simulados
  const OWNER_HASH_A = ethers.id("Dados do Usuario A"); // Gera um hash keccak256 válido
  const OWNER_HASH_B = ethers.id("Dados do Usuario B");
  const META_HASH_TRANSACAO = ethers.id("Metadados da Venda: R$50k");

  beforeEach(async function () {
    // Pegar as carteiras de teste
    [owner, otherAccount] = await ethers.getSigners();

    // Fazer deploy do contrato antes de cada teste
    const ConsortiumRegistry = await ethers.getContractFactory("ConsortiumRegistry");
    registry = await ConsortiumRegistry.deploy();
  });

  describe("Registro", function () {
    it("Deve registrar um novo consorcio com sucesso", async function () {
      await expect(registry.registerConsortium(CONSORTIUM_ID_1, OWNER_HASH_A))
        .to.emit(registry, "ConsortiumRegistered")
        .withArgs(CONSORTIUM_ID_1, OWNER_HASH_A);

      // Verificar se gravou na blockchain
      expect(await registry.currentOwnerHash(CONSORTIUM_ID_1)).to.equal(OWNER_HASH_A);
    });

    it("Deve falhar ao tentar registrar o mesmo ID duas vezes", async function () {
      await registry.registerConsortium(CONSORTIUM_ID_1, OWNER_HASH_A);
      
      await expect(
        registry.registerConsortium(CONSORTIUM_ID_1, OWNER_HASH_B)
      ).to.be.revertedWith("Consorcio ja registrado");
    });
    
    it("Nao deve permitir que estranhos registrem consorcios", async function () {
      // Conecta com 'otherAccount' (não admin) e tenta chamar a função
      await expect(
        registry.connect(otherAccount).registerConsortium(CONSORTIUM_ID_2, OWNER_HASH_B)
      ).to.be.revertedWithCustomError(registry, "OwnableUnauthorizedAccount");
    });
  });

  describe("Transferencia", function () {
    beforeEach(async function () {
      // Registra um consórcio inicial para testar a transferência
      await registry.registerConsortium(CONSORTIUM_ID_1, OWNER_HASH_A);
    });

    it("Deve transferir a titularidade corretamente", async function () {
      // Usamos anyValue no ultimo argumento (timestamp) para evitar erro de 1 segundo
      await expect(registry.transferOwnership(CONSORTIUM_ID_1, OWNER_HASH_B, META_HASH_TRANSACAO))
        .to.emit(registry, "ConsortiumTransferred")
        .withArgs(CONSORTIUM_ID_1, OWNER_HASH_B, META_HASH_TRANSACAO, anyValue);
        
      // Verifica se o dono atual mudou
      expect(await registry.currentOwnerHash(CONSORTIUM_ID_1)).to.equal(OWNER_HASH_B);
    });

    it("Deve gravar o historico corretamente", async function () {
      await registry.transferOwnership(CONSORTIUM_ID_1, OWNER_HASH_B, META_HASH_TRANSACAO);
      
      const count = await registry.getHistoryCount(CONSORTIUM_ID_1);
      expect(count).to.equal(1);
      
      // Pega o registro do histórico (index 0)
      const record = await registry.transferHistory(CONSORTIUM_ID_1, 0);
      expect(record.previousOwnerHash).to.equal(OWNER_HASH_A);
      expect(record.transactionMetaHash).to.equal(META_HASH_TRANSACAO);
    });

    it("Deve falhar se tentar transferir consorcio inexistente", async function () {
      await expect(
        registry.transferOwnership(CONSORTIUM_ID_2, OWNER_HASH_B, META_HASH_TRANSACAO)
      ).to.be.revertedWith("Consorcio nao existe");
    });
  });
});

// Helper para pegar timestamp (opcional, mas útil para asserts precisos)
async function timeFromBlock() {
    const blockNum = await ethers.provider.getBlockNumber();
    const block = await ethers.provider.getBlock(blockNum);
    return block.timestamp; // Para o teste exato, pode precisar de ajuste, mas 'any' serve
}