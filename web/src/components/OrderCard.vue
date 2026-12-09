<script setup lang="ts">
import { rub } from "../money";
import type { Order } from "../types";

defineProps<{ order: Order }>();

function when(value: string): string {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "Дата не указана" : date.toLocaleString("ru-RU");
}
</script>

<template>
  <article class="order-card surface">
    <div class="section-heading">
      <div>
        <h2>Заказ № {{ order.id }}</h2>
        <p class="muted">
          <time :datetime="order.created_at">{{ when(order.created_at) }}</time>
        </p>
      </div>
      <strong class="price">{{ rub(order.total) }}</strong>
    </div>
    <ul class="order-items">
      <li v-for="(item, index) in order.items" :key="index">
        <div>
          {{ item.title }} <span class="muted">× {{ item.quantity }}</span>
        </div>
        <div>{{ rub(item.price * item.quantity) }}</div>
      </li>
    </ul>
  </article>
</template>
