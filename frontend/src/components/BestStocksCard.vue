<script setup lang="ts">
import StockCarousel from './StockCarousel.vue';
</script>

<template>
  <div class="relative overflow-hidden rounded-2xl bg-[#2a292e] p-8 shadow-xl mb-15 group">
    <div class="relative flex flex-col space-y-5">
      <!-- Text Content -->
      <div class="space-y-4">
        <div
          class="inline-flex items-center rounded-full bg-emerald-500/10 px-3 py-1 text-sm font-medium text-emerald-400 ring-1 ring-inset ring-emerald-500/20">
          Top Picks
        </div>
        <h2 class="text-3xl font-bold tracking-tight text-white sm:text-4xl">
          Best Stocks to Invest
        </h2>
        <p class="text-gray-300">
          Discover our selection of high-potential stocks.
          Our algorithms analyze market trends to bring you the most promising investment opportunities for your
          portfolio.
        </p>
      </div>

      <StockCarousel />
    </div>
  </div>
</template>
