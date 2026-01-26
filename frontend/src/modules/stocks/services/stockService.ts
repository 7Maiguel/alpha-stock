import adaptStockList from '../adapters/stockAdapter';
import type { Stock } from '../interfaces/Stock';

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL;

export const getStocks = async (keyword: string = ''): Promise<Stock[]> => {
  const url = keyword
    ? `${API_BASE_URL}/stocks?keyword=${encodeURIComponent(keyword)}`
    : `${API_BASE_URL}/stocks`;

  const response = await fetch(url);
  if (!response.ok) {
    throw new Error(`HTTP error! status: ${response.status}`);
  }
  const data = await response.json();
  return adaptStockList(data);
};  

export const getBestStocks = async (): Promise<Stock[]> => {
  const url = `${API_BASE_URL}/stocks/best`;
  const response = await fetch(url);
  if (!response.ok) {
    throw new Error(`HTTP error! status: ${response.status}`);
  }
  const data = await response.json();
  return adaptStockList(data);
};
