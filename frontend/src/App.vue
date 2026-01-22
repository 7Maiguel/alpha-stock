<script setup lang="ts">
import StockTable from './components/StockTable.vue';
import BestStocksCard from './components/BestStocksCard.vue';
</script>

<template>
  <header class="mb-8 pt-8">
    <h1 class="text-4xl md:text-6xl font-extrabold tracking-tight bg-clip-text text-transparent bg-emerald-400 mb-2">
      Mole Stock
    </h1>
    <p class="text-lg max-w-2xl">Advanced market intelligence and analysis dashboard</p>
  </header>

  <main>
    <BestStocksCard />
    <StockTable />
  </main>
</template>

<style>
@keyframes fade-in-down {
  0% {
    opacity: 0;
    transform: translateY(-20px);
  }

  100% {
    opacity: 1;
    transform: translateY(0);
  }
}

.animate-fade-in-down {
  animation: fade-in-down 0.8s ease-out;
}
</style>