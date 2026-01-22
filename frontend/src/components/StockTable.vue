<script setup lang="ts">
import { ref, onMounted } from 'vue';
import type { Stock } from '../types/Stock';
import { adaptStockList } from '../adapters/stockAdapter';
import SearchBar from './SearchBar.vue';

const stocks = ref<Stock[]>([]);
const loading = ref(true);
const error = ref<string | null>(null);

const fetchStocks = async (query: string = '') => {
  loading.value = true;
  error.value = null;
  try {
    const url = query
      ? `http://localhost:8080/stocks?keyword=${encodeURIComponent(query)}`
      : 'http://localhost:8080/stocks';

    const response = await fetch(url);
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }
    const data = await response.json();
    stocks.value = adaptStockList(data);
  } catch (err: any) {
    console.error('Error fetching stocks:', err);
    error.value = 'Failed to load stock data. Please ensure the API is running.';
  } finally {
    setTimeout(() => {
      loading.value = false;
    }, 500);
  }
};

const handleSearch = (query: string) => {
  fetchStocks(query);
};

onMounted(() => {
  fetchStocks();
});

const getActionColor = (action: string) => {
  switch (action) {
    case 'target lowered by':
      return 'bg-rose-500/20 text-rose-400 border-rose-500/30';
    case 'target raised by':
      return 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30';
    default:
      return 'bg-yellow-500/20 text-yellow-400 border-yellow-500/30';
  }
};
</script>

<template>
  <div class="flex items-center mb-6">
    <h2 class="text-2xl font-semibold mr-6">
      📈 All Stocks
    </h2>
    <SearchBar @search="handleSearch" />
  </div>

  <div v-if="loading"
    class="h-[50vh] flex justify-center items-center border border-white/5 bg-[#2a292e]/50 backdrop-blur-md rounded-xl">
    <div class="animate-spin rounded-full h-12 w-12 border-b-2 border-emerald-400"></div>
  </div>

  <div v-else-if="error"
    class="h-[50vh] flex justify-center items-center border border-rose-500/20 bg-rose-500/5 backdrop-blur-md rounded-xl text-rose-400">
    <div class="text-center">
      <p class="text-lg font-medium mb-2">Unavailable</p>
      <p class="text-sm opacity-80">{{ error }}</p>
    </div>
  </div>

  <div v-else class="rounded-xl border border-white/5 bg-[#2a292e]/50 backdrop-blur-md shadow-xl">
    <table class="w-full text-left border-collapse relative">
      <thead class="sticky top-0 z-10">
        <tr class="border-b border-white/5 bg-[#2a292e]">
          <th class="py-4 px-6 text-xs font-medium uppercase tracking-wider text-gray-400">Ticker</th>
          <th class="py-4 px-6 text-xs font-medium uppercase tracking-wider text-gray-400">Company</th>
          <th class="py-4 px-6 text-xs font-medium uppercase tracking-wider text-gray-400">Brokerage</th>
          <th class="py-4 px-6 text-xs font-medium uppercase tracking-wider text-gray-400 text-center">Action</th>
          <th class="py-4 px-6 text-xs font-medium uppercase tracking-wider text-gray-400">Rating From</th>
          <th class="py-4 px-6 text-xs font-medium uppercase tracking-wider text-gray-400">Rating To</th>
          <th class="py-4 px-6 text-xs font-medium uppercase tracking-wider text-gray-400 text-right">Target From</th>
          <th class="py-4 px-6 text-xs font-medium uppercase tracking-wider text-gray-400 text-right">Target To</th>
        </tr>
      </thead>
      <tbody class="divide-y divide-white/5">
        <tr v-if="stocks.length === 0" class="h-[40vh] text-center">
          <td colspan="8" class="text-gray-500">
            No stock data available
          </td>
        </tr>

        <tr v-else v-for="stock in stocks" :key="stock.id"
          class="group hover:bg-white/2 transition-colors duration-200">
          <td class="py-4 px-6 font-medium text-white group-hover:text-emerald-400 transition-colors">
            {{ stock.ticker }}
          </td>
          <td class="py-4 px-6 text-gray-300">
            {{ stock.company }}
          </td>
          <td class="py-4 px-6 text-gray-300">
            {{ stock.brokerage }}
          </td>
          <td class="py-4 px-6 text-center">
            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border"
              :class="getActionColor(stock.action)">
              {{ stock.action.toUpperCase() }}
            </span>
          </td>
          <td class="py-4 px-6 text-white text-sm">
            {{ stock.ratingFrom }}
          </td>
          <td class="py-4 px-6 text-white text-sm">
            {{ stock.ratingTo }}
          </td>
          <td class="py-4 px-6 text-right font-mono text-gray-300">
            {{ stock.targetFrom }}
          </td>
          <td class="py-4 px-6 text-right font-mono font-semibold">
            <span :class="stock.targetTo > stock.targetFrom ? 'text-emerald-400' : 'text-rose-400'">
              {{ stock.targetTo }}
            </span>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
