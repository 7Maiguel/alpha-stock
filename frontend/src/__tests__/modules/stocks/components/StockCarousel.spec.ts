import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount } from '@vue/test-utils';
import type { VueWrapper } from '@vue/test-utils';
import StockCarousel from '@/modules/stocks/components/StockCarousel.vue';
import { getBestStocks } from '@/modules/stocks/services/stockService';
import type { Stock } from '@/modules/stocks/interfaces/Stock';

// Mock the service
vi.mock('@/modules/stocks/services/stockService', () => ({
  getBestStocks: vi.fn(),
}));

const mockGetBestStocks = vi.mocked(getBestStocks);

const createWrapper = async (): Promise<VueWrapper> => {
  const wrapper = mount(StockCarousel);
  await wrapper.vm.$nextTick();
  return wrapper;
};

describe('StockCarousel', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('calls fetchStocks on mount', async () => {
    mockGetBestStocks.mockResolvedValue([]);
    await createWrapper();
    expect(mockGetBestStocks).toHaveBeenCalled();
  });


  it('logs error on fetch failure', async () => {
    const consoleSpy = vi.spyOn(console, 'error').mockImplementation(() => {});
    mockGetBestStocks.mockRejectedValue(new Error('API error'));
    await createWrapper();
    expect(consoleSpy).toHaveBeenCalledWith('Error fetching stocks:', expect.any(Error));
    consoleSpy.mockRestore();
  });

  it('renders stocks correctly', async () => {
    const mockStocks: Stock[] = [
      { id: 1, ticker: 'AAPL', company: 'Apple Inc.', brokerage: 'Test', action: 'Buy', ratingFrom: 'Hold', ratingTo: 'Buy', targetFrom: '150', targetTo: '200' },
      { id: 2, ticker: 'GOOGL', company: 'Alphabet Inc.', brokerage: 'Test', action: 'Hold', ratingFrom: 'Buy', ratingTo: 'Hold', targetFrom: '2500', targetTo: '2600' }
    ];
    mockGetBestStocks.mockResolvedValue(mockStocks);
    const wrapper = await createWrapper();
    const stockItems = wrapper.findAll('[data-testid="stock-item"]');
    expect(stockItems).toHaveLength(2);
    expect(stockItems[0]!.text()).toContain('AAPL');
    expect(stockItems[0]!.text()).toContain('Apple Inc.');
    expect(stockItems[1]!.text()).toContain('GOOGL');
    expect(stockItems[1]!.text()).toContain('Alphabet Inc.');
  });
});