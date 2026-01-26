<script setup lang="ts">
import { ref, onMounted } from 'vue';
import type { Stock } from '../interfaces/Stock';
import { getBestStocks } from '../services/stockService';

const stocks = ref<Stock[]>([]);

const fetchStocks = async () => {
  try {
    stocks.value = await getBestStocks();
  } catch (error) {
    console.error('Error fetching stocks:', error);
  }
};

onMounted(() => {
  fetchStocks();
});
</script>

<template>
  <div class="flex gap-6 overflow-x-auto">
    <div v-for="stock in stocks" :key="stock.ticker" data-testid="stock-item"
      class="flex items-center flex-1 gap-2 rounded-xl bg-white/5 p-4 backdrop-blur-sm transition-colors duration-300 hover:bg-white/10 border border-white/5">
      <div class="flex items-center gap-3 mb-3">
        <span class="text-2xl pt-1">🔥</span>
      </div>
      <h3 class="text-white font-semibold text-lg">{{ stock.ticker }}</h3>
      <p class="text-gray-300">{{ stock.company }}</p>
    </div>
  </div>
</template>
