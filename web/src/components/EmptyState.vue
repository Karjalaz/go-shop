<script setup lang="ts">
defineProps<{ title: string; text: string }>();
</script>

<template>
  <div class="empty-state surface">
    <span class="empty-state__mark" aria-hidden="true">◇</span>
    <h2>{{ title }}</h2>
    <p class="muted">{{ text }}</p>
    <slot />
  </div>
</template>
