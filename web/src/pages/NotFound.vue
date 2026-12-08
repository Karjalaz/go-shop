<script setup lang="ts">
import EmptyState from "../components/EmptyState.vue";
</script>

<template>
  <div class="page-heading">
    <p class="eyebrow">404</p>
    <h1>Страница не найдена</h1>
  </div>
  <EmptyState title="Кажется, здесь ничего нет" text="Проверьте адрес или вернитесь к покупкам."
    ><RouterLink class="button button--primary" to="/">Открыть каталог</RouterLink></EmptyState
  >
</template>
