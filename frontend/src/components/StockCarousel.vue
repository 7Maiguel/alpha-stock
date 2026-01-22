<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue';
import type { Stock } from '@/types/Stock';

const stocks = ref<Stock[]>([]);
let intervalId: number;

const fetchStocks = async () => {
  try {
    const response = await fetch('http://localhost:8080/stocks/target-raised');
    if (response.ok) {
      stocks.value = await response.json();
    }
  } catch (error) {
    console.error('Error fetching stocks:', error);
  }
};

onMounted(() => {
  fetchStocks();
  intervalId = setInterval(fetchStocks, 30000);
});

onUnmounted(() => {
  clearInterval(intervalId);
});
</script>

<template>
  <div class="flex gap-6 overflow-x-auto">
    <div v-for="stock in stocks" :key="stock.ticker"
      class="flex items-center flex-1 gap-2 rounded-xl bg-white/5 p-4 backdrop-blur-sm transition-colors duration-300 hover:bg-white/10 border border-white/5">
      <div class="flex items-center gap-3 mb-3">
        <span class="text-2xl pt-1">🔥</span>
      </div>
      <h3 class="text-white font-semibold text-lg">{{ stock.ticker }}</h3>
      <p class="text-gray-300">{{ stock.company }}</p>
      <!-- <div class="mt-2 flex items-baseline gap-2">
        <span class="text-emerald-400 font-bold">{{ item.growth }}</span>
        <span class="text-xs text-gray-400">Growth</span>
      </div> -->
    </div>
  </div>
</template>
