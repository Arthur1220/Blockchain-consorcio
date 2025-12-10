// URL da API pública do CoinGecko para cotação do Ethereum em BRL
const API_URL = 'https://api.coingecko.com/api/v3/simple/price?ids=ethereum&vs_currencies=brl';

// Valor de fallback caso a API esteja fora do ar (ex: R$ 20.000)
const FALLBACK_PRICE = 20000;

export async function getEthToBrlRate() {
  try {
    const response = await fetch(API_URL);
    if (!response.ok) throw new Error('Falha na API de cotação');
    
    const data = await response.json();
    return data.ethereum.brl;
  } catch (error) {
    console.warn('Erro ao buscar cotação ETH/BRL, usando valor aproximado:', error);
    return FALLBACK_PRICE;
  }
}

export function formatBRL(value) {
  return new Intl.NumberFormat('pt-BR', {
    style: 'currency',
    currency: 'BRL'
  }).format(value);
}