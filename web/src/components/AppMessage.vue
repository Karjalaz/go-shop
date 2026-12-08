<script setup lang="ts">
withDefaults(defineProps<{ kind?: "error" | "success" | "info" }>(), { kind: "error" });
</script>

<template>
  <div class="message" :class="`message--${kind}`" :role="kind === 'error' ? 'alert' : 'status'">
    <slot />
  </div>
</template>
