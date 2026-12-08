<script setup lang="ts">
import { rub } from "../money";
import type { CartItem } from "../types";

defineProps<{ item: CartItem; disabled: boolean }>();
defineEmits<{ quantity: [value: number]; remove: [] }>();
</script>

<template>
  <li class="cart-row">
    <div class="cart-row__product">
      <RouterLink class="item-title" :to="`/products/${item.product_id}`">{{
        item.title
      }}</RouterLink>
      <p class="muted">{{ rub(item.price) }} за штуку</p>
    </div>
    <div class="quantity" role="group" :aria-label="`Количество: ${item.title}`">
      <button
        type="button"
        :disabled="disabled || item.quantity <= 1"
        :aria-label="`Уменьшить количество: ${item.title}`"
        @click="$emit('quantity', item.quantity - 1)"
      >
        −
      </button>
      <span aria-live="polite">{{ item.quantity }}</span>
      <button
        type="button"
        :disabled="disabled"
        :aria-label="`Увеличить количество: ${item.title}`"
        @click="$emit('quantity', item.quantity + 1)"
      >
        +
      </button>
    </div>
    <strong class="cart-row__total">{{ rub(item.price * item.quantity) }}</strong>
    <button
      class="button button--text"
      type="button"
      :disabled="disabled"
      :aria-label="`Убрать из корзины: ${item.title}`"
      @click="$emit('remove')"
    >
      Убрать
    </button>
  </li>
</template>
