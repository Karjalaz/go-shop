<script setup lang="ts">
import { onMounted, ref } from "vue";
import { getOrders, ORDERS_ENABLED } from "../services/orders";
import { useFeedback } from "../composables/useFeedback";
import type { Order } from "../types";
import AppMessage from "../components/AppMessage.vue";
import EmptyState from "../components/EmptyState.vue";
import LoadingState from "../components/LoadingState.vue";
import OrderCard from "../components/OrderCard.vue";

const orders = ref<Order[]>([]);
const loading = ref(false);
const { error, reset, report } = useFeedback();

async function load() {
  // TODO(этап 11): ORDERS_ENABLED переключается в services/orders.ts.
  if (!ORDERS_ENABLED) return;
  loading.value = true;
  reset();
  try {
    orders.value = await getOrders();
  } catch (cause) {
    await report(cause);
  } finally {
    loading.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="page-heading">
    <p class="eyebrow">Личный кабинет</p>
    <h1>Заказы</h1>
    <p class="muted">История ваших покупок в одном месте.</p>
  </div>
  <EmptyState
    v-if="!ORDERS_ENABLED"
    title="Заказы скоро появятся"
    text="Мы готовим оформление заказов. Пока можно добавить понравившиеся товары в корзину."
    ><RouterLink class="button button--outline" to="/cart">В корзину</RouterLink></EmptyState
  >
  <template v-else>
    <AppMessage v-if="error"
      >{{ error }}
      <button class="inline-button" type="button" @click="load">Повторить</button></AppMessage
    >
    <LoadingState v-if="loading" text="Загружаем заказы…" />
    <template v-else-if="!error">
      <EmptyState
        v-if="!orders.length"
        title="Пока ни одного заказа"
        text="Начните с каталога и добавьте нужные товары в корзину."
        ><RouterLink class="button button--primary" to="/">Открыть каталог</RouterLink></EmptyState
      >
      <div v-else class="orders-list">
        <OrderCard v-for="order in orders" :key="order.id" :order="order" />
      </div>
    </template>
  </template>
</template>
