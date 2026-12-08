<script setup lang="ts">
import { ref } from "vue";
import { RouterLink, RouterView, useRouter } from "vue-router";
import { api, errorMessage } from "./api";
import { restoreSession, session, setUser } from "./session";
import AppMessage from "./components/AppMessage.vue";

const router = useRouter();
const pending = ref(false);
const retrying = ref(false);
const error = ref("");

async function logout() {
  if (pending.value) return;
  pending.value = true;
  error.value = "";
  try {
    await api("/logout", { method: "POST" });
    setUser(null);
    await router.push("/");
  } catch (cause) {
    error.value = errorMessage(cause);
  } finally {
    pending.value = false;
  }
}

async function retrySession() {
  retrying.value = true;
  try {
    await restoreSession(true);
  } finally {
    retrying.value = false;
  }
}
</script>

<template>
  <a class="skip-link" href="#main">Перейти к содержимому</a>
  <header class="header">
    <div class="header__inner">
      <RouterLink class="logo" to="/" aria-label="Магазин — главная"
        ><span class="logo__mark" aria-hidden="true">м.</span>Магазин</RouterLink
      >
      <nav class="nav" aria-label="Основная навигация">
        <RouterLink to="/" active-class="" exact-active-class="is-active">Каталог</RouterLink>
        <RouterLink to="/cart" active-class="is-active">Корзина</RouterLink>
        <RouterLink to="/orders" active-class="is-active">Заказы</RouterLink>
      </nav>
      <div class="account">
        <template v-if="session.user">
          <span class="account__email" :title="session.user.email">{{ session.user.email }}</span>
          <button
            class="button button--outline button--small"
            type="button"
            :disabled="pending"
            @click="logout"
          >
            {{ pending ? "Выходим…" : "Выйти" }}
          </button>
        </template>
        <template v-else>
          <RouterLink class="account__login" to="/login">Войти</RouterLink>
          <RouterLink class="button button--outline button--small" to="/register"
            >Регистрация</RouterLink
          >
        </template>
      </div>
    </div>
  </header>
  <main id="main" class="container" tabindex="-1">
    <AppMessage v-if="error">{{ error }}</AppMessage>
    <AppMessage v-if="session.error">
      Не удалось проверить вход. {{ session.error }}
      <button class="inline-button" type="button" :disabled="retrying" @click="retrySession">
        {{ retrying ? "Проверяем…" : "Повторить" }}
      </button>
    </AppMessage>
    <RouterView />
  </main>
  <footer class="footer">
    <div class="container">
      <span class="footer__brand">Магазин</span><span>Простые вещи для каждого дня</span>
    </div>
  </footer>
</template>
