const { buildModule } = require("@nomicfoundation/hardhat-ignition/modules");

module.exports = buildModule("ConsortiumModule", (m) => {
  // Faz o deploy do contrato "ConsortiumRegistry"
  const consortiumRegistry = m.contract("ConsortiumRegistry");

  // Retorna a instância para podermos interagir depois
  return { consortiumRegistry };
});