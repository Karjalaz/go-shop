<script setup lang="ts">
import { onScopeDispose, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { api } from "../api";
import { useFeedback } from "../composables/useFeedback";
import type { Product } from "../types";
import AppMessage from "../components/AppMessage.vue";
import EmptyState from "../components/EmptyState.vue";
import LoadingState from "../components/LoadingState.vue";
import ProductCard from "../components/ProductCard.vue";

const route = useRoute();
const router = useRouter();
const q = ref("");
const items = ref<Product[]>([]);
const loading = ref(false);
const { error, reset, report } = useFeedback();
let controller: AbortController | undefined;

async function load() {
  controller?.abort();
  const request = new AbortController();
  controller = request;
  loading.value = true;
  reset();
  const query = typeof route.query.q === "string" ? route.query.q.trim() : "";
  try {
    items.value = await api<Product[]>(
      query ? `/products?q=${encodeURIComponent(query)}` : "/products",
      { signal: request.signal },
    );
  } catch (cause) {
    if (!request.signal.aborted) await report(cause);
  } finally {
    if (!request.signal.aborted) loading.value = false;
  }
}

function search() {
  const query = q.value.trim();
  const current = typeof route.query.q === "string" ? route.query.q : "";
  if (query === current) return load();
  return router.push({ path: "/", query: query ? { q: query } : {} });
}

watch(
  () => route.query.q,
  (query) => {
    q.value = typeof query === "string" ? query : "";
    void load();
  },
  { immediate: true },
);
onScopeDispose(() => controller?.abort());
</script>

<template>
  <section class="catalog-intro">
    <p class="eyebrow">Небольшой магазин · Большие мелочи</p>
    <h1>Вещи, которые<br />пригодятся каждый день.</h1>
    <p class="muted">Выбирайте в каталоге и сохраняйте нужное в своей корзине.</p>
  </section>
  <section aria-labelledby="catalog-title">
    <div class="section-heading catalog-heading">
      <div>
        <h2 id="catalog-title">Каталог</h2>
        <p v-if="!loading && !error" class="muted">Найдено товаров: {{ items.length }}</p>
      </div>
      <form class="search" role="search" @submit.prevent="search">
        <label class="sr-only" for="catalog-search">Поиск по названию</label>
        <input id="catalog-search" v-model="q" type="search" placeholder="Поиск по названию" />
        <button class="button button--primary" type="submit">Найти</button>
      </form>
    </div>
    <AppMessage v-if="error"
      >{{ error }}
      <button class="inline-button" type="button" @click="load">Повторить</button></AppMessage
    >
    <LoadingState v-if="loading" text="Загружаем каталог…" />
    <template v-else-if="!error">
      <div v-if="items.length" class="product-grid">
        <ProductCard v-for="item in items" :key="item.id" :product="item" />
      </div>
      <EmptyState
        v-else
        :title="route.query.q ? 'Ничего не нашлось' : 'Каталог пока пуст'"
        :text="
          route.query.q
            ? 'Попробуйте другое название или посмотрите весь каталог.'
            : 'Товары появятся здесь чуть позже.'
        "
      >
        <RouterLink v-if="route.query.q" class="button button--outline" to="/"
          >Весь каталог</RouterLink
        >
      </EmptyState>
    </template>
  </section>
</template>
