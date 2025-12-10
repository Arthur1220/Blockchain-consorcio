const fs = require('fs');

// Caminho onde o Hardhat salvou o artefato compilado
const artifactPath = './artifacts/contracts/ConsortiumRegistry.sol/ConsortiumRegistry.json';

try {
    const artifact = JSON.parse(fs.readFileSync(artifactPath, 'utf8'));

    // Salva a ABI
    fs.writeFileSync('ConsortiumRegistry.abi', JSON.stringify(artifact.abi));
    console.log('✅ ABI extraída para ConsortiumRegistry.abi');

    // Salva o Bytecode (Binário)
    fs.writeFileSync('ConsortiumRegistry.bin', artifact.bytecode);
    console.log('✅ Bytecode extraído para ConsortiumRegistry.bin');

} catch (err) {
    console.error('❌ Erro: Certifique-se de que rodou "npx hardhat compile" antes.', err);
}