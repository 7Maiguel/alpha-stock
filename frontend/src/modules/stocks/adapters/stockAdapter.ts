import type { Stock, StockDTO } from '../interfaces/Stock';

const adaptStockList = (data: StockDTO[]): Stock[] => {
  if (!Array.isArray(data)) {
    console.warn('Expected array for stock list, got:', data);
    return [];
  }
  
  return data.map((item) => ({
    id: item.id,
    ticker: item.ticker,
    company: item.company,
    brokerage: item.brokerage,
    action: item.action,
    ratingFrom: item.rating_from,
    ratingTo: item.rating_to,
    targetFrom: `$${item.target_from.toFixed(2).replace('.', ',')}`,
    targetTo: `$${item.target_to.toFixed(2).replace('.', ',')}`,
  }));
};

export default adaptStockList;
