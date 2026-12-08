<script setup lang="ts">
withDefaults(defineProps<{ text?: string }>(), { text: "Загружаем…" });
</script>

<template>
  <p class="loading" role="status"><span class="spinner" aria-hidden="true"></span>{{ text }}</p>
</template>
