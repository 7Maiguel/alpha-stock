<script setup lang="ts">
import { ref } from 'vue';

const searchValue = ref<string>('');
const hadValue = ref<boolean>(false);

const emit = defineEmits<{
  (e: 'search', value: string): void;
}>();


const handleEnter = () => {
  if (searchValue.value.trim()) {
    emit('search', searchValue.value.trim());
    hadValue.value = true;
  }
};

const handleBackspace = () => {
  if (searchValue.value.trim() === '' && hadValue.value) {
    emit('search', '');
    hadValue.value = false;
  }
};

</script>

<template>
  <div class="relative group">
    <div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
      <svg class="h-5 w-5 text-gray-400 group-focus-within:text-emerald-400 transition-colors"
        xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
        <path fill-rule="evenodd"
          d="M8 4a4 4 0 100 8 4 4 0 000-8zM2 8a6 6 0 1110.89 3.476l4.817 4.817a1 1 0 01-1.414 1.414l-4.816-4.816A6 6 0 012 8z"
          clip-rule="evenodd" />
      </svg>
    </div>
    <input v-model="searchValue" type="text" placeholder="Search stocks..."
      class="block w-64 pl-10 pr-3 py-2 border border-white/10 rounded-lg leading-1 bg-white/5 text-gray-300 placeholder-gray-500 focus:outline-none focus:bg-white/10 focus:ring-1 focus:ring-emerald-500/50 focus:border-emerald-500/50 focus:placeholder:text-gray-300 sm:text-sm transition-all duration-200"
      @keyup.enter="handleEnter" @keyup.backspace="handleBackspace" />
  </div>
</template>
