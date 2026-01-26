import { describe, it, expect, vi } from 'vitest';
import adaptStockList from '@/modules/stocks/adapters/stockAdapter';
import type { StockDTO } from '@/modules/stocks/interfaces/Stock';

describe('adaptStockList', () => {
  it('should adapt a list of StockDTO to Stock array', () => {
    const mockData: StockDTO[] = [
      {
        id: 1,
        ticker: 'AAPL',
        company: 'Apple Inc.',
        brokerage: 'Goldman Sachs',
        action: 'Buy',
        rating_from: 'Buy',
        rating_to: 'Strong Buy',
        target_from: 150.50,
        target_to: 200.75,
      },
    ];

    const result = adaptStockList(mockData);

    expect(result).toEqual([
      {
        id: 1,
        ticker: 'AAPL',
        company: 'Apple Inc.',
        brokerage: 'Goldman Sachs',
        action: 'Buy',
        ratingFrom: 'Buy',
        ratingTo: 'Strong Buy',
        targetFrom: '$150,50',
        targetTo: '$200,75',
      },
    ]);
  });

  it('should return empty array for empty input', () => {
    const result = adaptStockList([]);
    expect(result).toEqual([]);
  });

  it('should return empty array and warn for non-array input', () => {
    const consoleWarnSpy = vi.spyOn(console, 'warn').mockImplementation(() => {});
    const result = adaptStockList('invalid' as any);
    expect(result).toEqual([]);
    expect(consoleWarnSpy).toHaveBeenCalledWith('Expected array for stock list, got:', 'invalid');
    consoleWarnSpy.mockRestore();
  });

  it('should handle multiple items correctly', () => {
    const mockData: StockDTO[] = [
      {
        id: 1,
        ticker: 'AAPL',
        company: 'Apple',
        brokerage: 'GS',
        action: 'Buy',
        rating_from: 'Buy',
        rating_to: 'Buy',
        target_from: 100,
        target_to: 120,
      },
      {
        id: 2,
        ticker: 'GOOGL',
        company: 'Google',
        brokerage: 'MS',
        action: 'Hold',
        rating_from: 'Hold',
        rating_to: 'Sell',
        target_from: 2000.00,
        target_to: 1800.50,
      },
    ];

    const result = adaptStockList(mockData);

    expect(result).toHaveLength(2);
    expect(result[0]).toEqual({
      id: 1,
      ticker: 'AAPL',
      company: 'Apple',
      brokerage: 'GS',
      action: 'Buy',
      ratingFrom: 'Buy',
      ratingTo: 'Buy',
      targetFrom: '$100,00',
      targetTo: '$120,00',
    });
    expect(result[1]).toEqual({
      id: 2,
      ticker: 'GOOGL',
      company: 'Google',
      brokerage: 'MS',
      action: 'Hold',
      ratingFrom: 'Hold',
      ratingTo: 'Sell',
      targetFrom: '$2000,00',
      targetTo: '$1800,50',
    });
  });
});