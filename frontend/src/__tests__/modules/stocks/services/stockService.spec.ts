import { describe, it, expect, vi, beforeEach, type Mock } from 'vitest'
import { getStocks, getBestStocks } from '@/modules/stocks/services/stockService'

// Mock the adapter
vi.mock('@/modules/stocks/adapters/stockAdapter', () => ({
  default: vi.fn((data) => data),
}))

describe('stockService', () => {
  let fetchMock: Mock

  beforeEach(() => {
    fetchMock = vi.fn()
    global.fetch = fetchMock
  })

  describe('getStocks', () => {
    it('should fetch stocks without keyword', async () => {
      const mockResponseData = [{ id: 1, ticker: 'AAPL' }]

      fetchMock.mockResolvedValue({
        ok: true,
        json: async () => mockResponseData,
      })

      const result = await getStocks()
      expect(fetchMock).toHaveBeenCalledTimes(1)

      const url = fetchMock.mock.calls[0]![0]
      expect(url).toContain('/stocks')
      expect(url).not.toContain('keyword=')

      expect(result).toEqual(mockResponseData)
    })

    it('should fetch stocks with keyword', async () => {
      const keyword = 'apple'
      const mockResponseData = [{ id: 1, ticker: 'AAPL' }]

      fetchMock.mockResolvedValue({
        ok: true,
        json: async () => mockResponseData,
      })

      await getStocks(keyword)

      expect(fetchMock).toHaveBeenCalledTimes(1)
      const url = fetchMock.mock.calls[0]![0]
      expect(url).toContain(`/stocks?keyword=${encodeURIComponent(keyword)}`)
    })

    it('should throw error when response is not ok', async () => {
      fetchMock.mockResolvedValue({
        ok: false,
        status: 500,
      })

      await expect(getStocks()).rejects.toThrow('HTTP error! status: 500')
    })
  })

  describe('getBestStocks', () => {
    it('should fetch best stocks', async () => {
      const mockResponseData = [{ id: 2, ticker: 'GOOGL' }]

      fetchMock.mockResolvedValue({
        ok: true,
        json: async () => mockResponseData,
      })

      const result = await getBestStocks()

      expect(fetchMock).toHaveBeenCalledTimes(1)
      const url = fetchMock.mock.calls[0]![0]
      expect(url).toContain('/stocks/best')

      expect(result).toEqual(mockResponseData)
    })

    it('should throw error when response is not ok', async () => {
      fetchMock.mockResolvedValue({
        ok: false,
        status: 404,
      })

      await expect(getBestStocks()).rejects.toThrow('HTTP error! status: 404')
    })
  })
})
