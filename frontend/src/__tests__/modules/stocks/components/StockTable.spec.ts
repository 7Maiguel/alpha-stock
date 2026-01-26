import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { mount } from '@vue/test-utils';
import StockTable from '@/modules/stocks/components/StockTable.vue';
import { getStocks } from '@/modules/stocks/services/stockService';
import type { Stock } from '@/modules/stocks/interfaces/Stock';

const mockStocks: Stock[] = [
  {
    id: 1,
    ticker: 'AAPL',
    company: 'Apple Inc.',
    brokerage: 'Goldman Sachs',
    action: 'target raised by',
    ratingFrom: 'Buy',
    ratingTo: 'Strong Buy',
    targetFrom: '$150',
    targetTo: '$200'
  },
  {
    id: 2,
    ticker: 'GOOGL',
    company: 'Alphabet Inc.',
    brokerage: 'Morgan Stanley',
    action: 'target lowered by',
    ratingFrom: 'Hold',
    ratingTo: 'Sell',
    targetFrom: '$2800',
    targetTo: '$2500'
  }
];

vi.mock('@/modules/stocks/services/stockService', () => ({
  getStocks: vi.fn()
}));

const mockedGetStocks = vi.mocked(getStocks);

describe('StockTable', () => {
  let wrapper: any;

  beforeEach(() => {
    vi.clearAllMocks();
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.restoreAllMocks();
    if (wrapper) {
      wrapper.unmount();
    }
  });

  it('renders loading state initially', async () => {
    mockedGetStocks.mockImplementation(() => new Promise(() => {})); // Never resolves

    wrapper = mount(StockTable, {
      global: {
        stubs: ['SearchBar']
      }
    });

    await wrapper.vm.$nextTick();

    expect(wrapper.find('.animate-spin').exists()).toBe(true);
  });

  it('renders stocks after successful fetch', async () => {
    mockedGetStocks.mockResolvedValue(mockStocks);

    wrapper = mount(StockTable, {
      global: {
        stubs: ['SearchBar']
      }
    });

    await vi.runAllTimersAsync();
    await wrapper.vm.$nextTick();

    expect(wrapper.find('.animate-spin').exists()).toBe(false);
    expect(wrapper.text()).toContain('AAPL');
    expect(wrapper.text()).toContain('Apple Inc.');
    expect(wrapper.text()).toContain('Goldman Sachs');
    expect(wrapper.text()).toContain('TARGET RAISED BY');
    expect(wrapper.text()).toContain('$150');
    expect(wrapper.text()).toContain('$200');
  });

  it('renders error message on fetch failure', async () => {
    mockedGetStocks.mockRejectedValue(new Error('API error'));

    wrapper = mount(StockTable, {
      global: {
        stubs: ['SearchBar']
      }
    });

    await vi.runAllTimersAsync();
    await wrapper.vm.$nextTick();

    expect(wrapper.find('.animate-spin').exists()).toBe(false);
    expect(wrapper.text()).toContain('Unavailable');
    expect(wrapper.text()).toContain('Failed to load stock data. Please ensure the API is running.');
  });

  it('renders no data message when stocks array is empty', async () => {
    mockedGetStocks.mockResolvedValue([]);

    wrapper = mount(StockTable, {
      global: {
        stubs: ['SearchBar']
      }
    });

    await vi.runAllTimersAsync();
    await wrapper.vm.$nextTick();

    expect(wrapper.find('.animate-spin').exists()).toBe(false);
    expect(wrapper.text()).toContain('No stock data available');
  });

  it('calls fetchStocks with query on search', async () => {
    mockedGetStocks.mockResolvedValue([]);

    wrapper = mount(StockTable, {
      global: {
        stubs: ['SearchBar']
      }
    });

    await vi.runAllTimersAsync();
    await wrapper.vm.$nextTick();

    wrapper.vm.handleSearch('AAPL');

    expect(mockedGetStocks).toHaveBeenCalledWith('AAPL');
  });

  it('returns correct color class for action', () => {
    wrapper = mount(StockTable, {
      global: {
        stubs: ['SearchBar']
      }
    });

    expect(wrapper.vm.getActionColor('target lowered by')).toBe('bg-rose-500/20 text-rose-400 border-rose-500/30');
    expect(wrapper.vm.getActionColor('target raised by')).toBe('bg-emerald-500/20 text-emerald-400 border-emerald-500/30');
    expect(wrapper.vm.getActionColor('other')).toBe('bg-yellow-500/20 text-yellow-400 border-yellow-500/30');
  });
});