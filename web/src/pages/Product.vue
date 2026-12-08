<script setup lang="ts">
import { onScopeDispose, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { api, ApiError } from "../api";
import { rub } from "../money";
import { useFeedback } from "../composables/useFeedback";
import type { Product } from "../types";
import AddToCartButton from "../components/AddToCartButton.vue";
import AppMessage from "../components/AppMessage.vue";
import EmptyState from "../components/EmptyState.vue";
import LoadingState from "../components/LoadingState.vue";

const route = useRoute();
const product = ref<Product | null>(null);
const loading = ref(false);
const notFound = ref(false);
const { error, reset, report } = useFeedback();
let controller: AbortController | undefined;

async function load() {
  controller?.abort();
  const request = new AbortController();
  controller = request;
  reset();
  product.value = null;
  notFound.value = false;
  loading.value = false;
  const id = Number(route.params.id);
  if (!/^\d+$/.test(String(route.params.id)) || !Number.isSafeInteger(id) || id < 1) {
    notFound.value = true;
    return;
  }
  loading.value = true;
  try {
    product.value = await api<Product>(`/products/${id}`, { signal: request.signal });
  } catch (cause) {
    if (request.signal.aborted) return;
    if (cause instanceof ApiError && cause.status === 404) notFound.value = true;
    else await report(cause);
  } finally {
    if (!request.signal.aborted) loading.value = false;
  }
}

watch(() => route.params.id, load, { immediate: true });
onScopeDispose(() => controller?.abort());
</script>

<template>
  <RouterLink class="back-link" to="/">← В каталог</RouterLink>
  <LoadingState v-if="loading" text="Загружаем товар…" />
  <AppMessage v-else-if="error"
    >{{ error }}
    <button class="inline-button" type="button" @click="load">Повторить</button></AppMessage
  >
  <EmptyState
    v-else-if="notFound"
    title="Товар не найден"
    text="Возможно, он больше не доступен. Посмотрите другие товары в каталоге."
    ><RouterLink class="button button--outline" to="/">Открыть каталог</RouterLink></EmptyState
  >
  <article v-else-if="product" class="product-detail surface">
    <p class="eyebrow">Товар № {{ product.id }}</p>
    <h1>{{ product.title }}</h1>
    <span class="badge" :class="{ 'badge--muted': product.stock < 1 }">{{
      product.stock > 0 ? "В наличии" : "Нет в наличии"
    }}</span>
    <p class="muted">На складе: {{ product.stock }} шт.</p>
    <p class="price price--large">{{ rub(product.price) }}</p>
    <AddToCartButton :key="product.id" :product="product" />
  </article>
</template>
