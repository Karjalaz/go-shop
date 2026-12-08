<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { getCart, removeFromCart, setCartQuantity } from "../services/cart";
import { createOrder, ORDERS_ENABLED } from "../services/orders";
import { rub } from "../money";
import { useFeedback } from "../composables/useFeedback";
import type { CartItem } from "../types";
import AppMessage from "../components/AppMessage.vue";
import CartRow from "../components/CartRow.vue";
import EmptyState from "../components/EmptyState.vue";
import LoadingState from "../components/LoadingState.vue";

const router = useRouter();
const items = ref<CartItem[]>([]);
const loading = ref(true);
const loaded = ref(false);
const pending = ref(false);
const { error, note, reset, report } = useFeedback();
const total = computed(() =>
  items.value.reduce((sum, item) => sum + item.price * item.quantity, 0),
);
const count = computed(() => items.value.reduce((sum, item) => sum + item.quantity, 0));

async function load() {
  loading.value = true;
  reset();
  try {
    items.value = await getCart();
    loaded.value = true;
  } catch (cause) {
    loaded.value = false;
    await report(cause);
  } finally {
    loading.value = false;
  }
}

async function change(action: () => Promise<void>, message: string) {
  if (pending.value || loading.value) return;
  pending.value = true;
  reset();
  try {
    await action();
    // Получаем актуальные цены и количество с сервера после изменения.
    loaded.value = false;
    items.value = await getCart();
    loaded.value = true;
    note.value = message;
  } catch (cause) {
    await report(cause);
  } finally {
    pending.value = false;
  }
}

function setQuantity(item: CartItem, quantity: number) {
  if (!Number.isSafeInteger(quantity) || quantity < 1) return;
  return change(() => setCartQuantity(item.product_id, quantity), "Количество обновлено");
}

async function checkout() {
  if (!ORDERS_ENABLED || pending.value || !loaded.value || !items.value.length) return;
  pending.value = true;
  reset();
  try {
    // Сейчас createOrder — заглушка. Подключение API описано в services/orders.ts.
    const order = await createOrder();
    await router.push({ path: "/orders", query: { created: String(order.id) } });
  } catch (cause) {
    await report(cause);
  } finally {
    pending.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div class="page-heading">
    <p class="eyebrow">Ваш выбор</p>
    <h1>Корзина</h1>
    <p class="muted">Товары сохраняются в вашем аккаунте.</p>
  </div>
  <AppMessage v-if="error"
    >{{ error }}
    <button class="inline-button" type="button" :disabled="pending || loading" @click="load">
      Обновить корзину
    </button></AppMessage
  >
  <AppMessage v-if="note" kind="success">{{ note }}</AppMessage>
  <LoadingState v-if="loading" text="Загружаем корзину…" />
  <template v-else-if="loaded">
    <EmptyState
      v-if="!items.length"
      title="Здесь пока пусто"
      text="Посмотрите каталог — возможно, там есть именно то, что вам нужно."
      ><RouterLink class="button button--primary" to="/">Выбрать товары</RouterLink></EmptyState
    >
    <div v-else class="cart-layout" :aria-busy="pending">
      <section class="surface cart-list" aria-label="Товары в корзине">
        <ul>
          <CartRow
            v-for="item in items"
            :key="item.product_id"
            :item="item"
            :disabled="pending"
            @quantity="setQuantity(item, $event)"
            @remove="change(() => removeFromCart(item.product_id), 'Товар убран из корзины')"
          />
        </ul>
        <RouterLink class="back-link" to="/">← Продолжить покупки</RouterLink>
      </section>
      <aside class="cart-summary surface" aria-labelledby="summary-title">
        <h2 id="summary-title">Ваш заказ</h2>
        <div class="summary-line">
          <span class="muted">Товаров</span><span>{{ count }} шт.</span>
        </div>
        <div class="summary-line summary-line--total">
          <span>Итого</span><strong>{{ rub(total) }}</strong>
        </div>
        <button
          class="button button--primary button--full"
          type="button"
          :disabled="pending || !ORDERS_ENABLED"
          :aria-describedby="!ORDERS_ENABLED ? 'checkout-unavailable' : undefined"
          @click="checkout"
        >
          {{ pending ? "Подождите…" : "Оформить заказ" }}
        </button>
        <p v-if="!ORDERS_ENABLED" id="checkout-unavailable" class="field-hint">
          Оформление заказов скоро появится. Пока можно выбирать товары и сохранять их в корзине.
        </p>
        <p class="field-hint">
          Сумма рассчитана по текущим ценам. При оформлении магазин проверит стоимость и наличие.
        </p>
      </aside>
    </div>
  </template>
</template>
