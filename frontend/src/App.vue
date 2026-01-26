<script setup lang="ts">
import StockDashboard from './modules/stocks/views/StockDashboard.vue';
</script>

<template>
  <header class="mb-8 pt-8">
    <h1 class="text-6xl text-orange-300 font-extrabold mb-4">
      Alpha Stock
    </h1>
    <p class="text-lg max-w-2xl">Advanced market intelligence and analysis dashboard</p>
  </header>

  <main>
    <StockDashboard />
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