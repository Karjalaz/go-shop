<script setup lang="ts">
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { addToCart } from "../services/cart";
import { session } from "../session";
import { useFeedback } from "../composables/useFeedback";
import type { Product } from "../types";
import AppMessage from "./AppMessage.vue";

const props = defineProps<{ product: Product }>();
const route = useRoute();
const router = useRouter();
const pending = ref(false);
const { error, note, reset, report } = useFeedback();

async function add() {
  if (pending.value || props.product.stock < 1) return;
  reset();
  if (!session.user) {
    await router.push({ path: "/login", query: { redirect: route.fullPath } });
    return;
  }
  pending.value = true;
  try {
    await addToCart(props.product.id);
    note.value = "Добавлено в корзину";
  } catch (cause) {
    await report(cause);
  } finally {
    pending.value = false;
  }
}
</script>

<template>
  <div class="add-to-cart">
    <button
      class="button button--primary"
      type="button"
      :disabled="pending || product.stock < 1"
      :aria-busy="pending"
      @click="add"
    >
      {{ product.stock < 1 ? "Нет в наличии" : pending ? "Добавляем…" : "В корзину" }}
    </button>
    <AppMessage v-if="error">{{ error }}</AppMessage>
    <AppMessage v-if="note" kind="success"
      >{{ note }}. <RouterLink to="/cart">Открыть</RouterLink></AppMessage
    >
  </div>
</template>
