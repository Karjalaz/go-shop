<script setup lang="ts">
import { rub } from "../money";
import type { Product } from "../types";
import AddToCartButton from "./AddToCartButton.vue";

defineProps<{ product: Product }>();
</script>

<template>
  <article class="product-card surface">
    <div class="product-card__top">
      <span class="eyebrow">Товар № {{ product.id }}</span>
      <span class="badge" :class="{ 'badge--muted': product.stock < 1 }">{{
        product.stock > 0 ? "В наличии" : "Закончился"
      }}</span>
    </div>
    <h2>
      <RouterLink :to="`/products/${product.id}`">{{ product.title }}</RouterLink>
    </h2>
    <p class="muted stock">На складе: {{ product.stock }} шт.</p>
    <p class="price">{{ rub(product.price) }}</p>
    <AddToCartButton :product="product" />
  </article>
</template>
