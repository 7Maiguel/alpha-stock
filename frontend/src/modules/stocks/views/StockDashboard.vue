<script setup lang="ts">
import StockCarousel from '../components/StockCarousel.vue';
import StockTable from '../components/StockTable.vue';
</script>

<template>
  <div class="bg-[#2a292e] relative flex flex-col mb-12 p-6 space-y-5 rounded-xl shadow-xl">
    <div class="flex items-center space-x-5">
      <h2 class="text-4xl font-bold tracking-tight text-white">
        Best Stocks to Invest
      </h2>
      <div
        class="inline-flex items-center rounded-full bg-orange-500/10 mt-1 px-3 py-1 text-sm font-medium text-orange-500 ring-1 ring-inset ring-orange-500/20">
        Top Picks
      </div>
    </div>

    <p class="text-gray-300">
      Discover our selection of high-potential stocks.
      Our algorithms analyze market trends to bring you the most promising investment opportunities for your
      portfolio.
    </p>

    <StockCarousel />
  </div>

  <StockTable />
</template>