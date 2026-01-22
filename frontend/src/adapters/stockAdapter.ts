import type { Stock } from '../types/Stock';

export const adaptStock = (data: any): Stock => {
  return {
    id: data.id,
    ticker: data.ticker,
    company: data.company,
    brokerage: data.brokerage,
    action: data.action,
    ratingFrom: data.rating_from,
    ratingTo: data.rating_to,
    targetFrom: `$${data.target_from.toFixed(2).replace('.', ',')}`,
    targetTo: `$${data.target_to.toFixed(2).replace('.', ',')}`,
  };
};

export const adaptStockList = (data: Object[]): Stock[] => {
  if (!Array.isArray(data)) {
    console.warn('Expected array for stock list, got:', data);
    return [];
  }
  return data.map(adaptStock);
};
