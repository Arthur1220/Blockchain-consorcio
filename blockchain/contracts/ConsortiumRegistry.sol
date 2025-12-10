// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

// Importando controle de acesso para garantir que só seu Backend mexa aqui
import "@openzeppelin/contracts/access/Ownable.sol";

contract ConsortiumRegistry is Ownable {
    
    // ================= ESTRUTURAS =================

    struct TransferRecord {
        uint256 timestamp;
        bytes32 previousOwnerHash; // Hash do dono anterior
        bytes32 transactionMetaHash; // Hash dos dados da transação (valor, taxas, etc)
    }

    // ================= ESTADO (STORAGE) =================

    // Mapeia o UUID do Consórcio (bytes16) -> Hash do Dono Atual (bytes32)
    // UUID v4 tem 128 bits = 16 bytes. Economiza 50% de gás comparado a string.
    mapping(bytes16 => bytes32) public currentOwnerHash;

    // Histórico de transferências de cada consórcio
    mapping(bytes16 => TransferRecord[]) public transferHistory;

    // ================= EVENTOS =================
    // Eventos são vitais para o seu Backend em Go saber que deu certo
    
    event ConsortiumRegistered(bytes16 indexed consortiumId, bytes32 ownerHash);
    
    event ConsortiumTransferred(
        bytes16 indexed consortiumId, 
        bytes32 indexed newOwnerHash, 
        bytes32 metaHash,
        uint256 timestamp
    );

    // ================= CONSTRUTOR =================
    
    // Define quem fez o deploy (você) como 'owner' inicial
    constructor() Ownable(msg.sender) {}

    // ================= FUNÇÕES =================

    /**
     * @dev Registra um novo consórcio no sistema (Gênesis)
     * @param _consortiumId UUID do consórcio convertido para bytes16
     * @param _ownerHash Hash SHA256 dos dados do dono inicial
     */
    function registerConsortium(bytes16 _consortiumId, bytes32 _ownerHash) external onlyOwner {
        require(currentOwnerHash[_consortiumId] == bytes32(0), "Consorcio ja registrado");
        require(_ownerHash != bytes32(0), "Hash do dono invalido");
        
        currentOwnerHash[_consortiumId] = _ownerHash;
        
        emit ConsortiumRegistered(_consortiumId, _ownerHash);
    }

    /**
     * @dev Transfere a titularidade de um consórcio
     * @param _consortiumId UUID do consórcio
     * @param _newOwnerHash Hash do novo dono
     * @param _metaHash Hash dos metadados da transação (auditoria)
     */
    function transferOwnership(
        bytes16 _consortiumId, 
        bytes32 _newOwnerHash, 
        bytes32 _metaHash
    ) external onlyOwner {
        bytes32 previousOwner = currentOwnerHash[_consortiumId];
        
        // Validações
        require(previousOwner != bytes32(0), "Consorcio nao existe");
        require(_newOwnerHash != bytes32(0), "Hash do novo dono invalido");
        require(previousOwner != _newOwnerHash, "Novo dono deve ser diferente do atual");

        // 1. Grava histórico
        transferHistory[_consortiumId].push(TransferRecord({
            timestamp: block.timestamp,
            previousOwnerHash: previousOwner,
            transactionMetaHash: _metaHash
        }));

        // 2. Atualiza dono atual
        currentOwnerHash[_consortiumId] = _newOwnerHash;

        // 3. Emite evento para o Go capturar
        emit ConsortiumTransferred(_consortiumId, _newOwnerHash, _metaHash, block.timestamp);
    }

    // Função auxiliar para ver o tamanho do histórico
    function getHistoryCount(bytes16 _consortiumId) external view returns (uint256) {
        return transferHistory[_consortiumId].length;
    }

    /**
     * @dev Retorna todo o histórico de um consórcio de uma vez só
     */
    function getHistory(bytes16 _consortiumId) external view returns (TransferRecord[] memory) {
        return transferHistory[_consortiumId];
    }
}