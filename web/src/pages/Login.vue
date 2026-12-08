<script setup lang="ts">
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { api, errorMessage } from "../api";
import { session, setUser } from "../session";
import type { User } from "../types";
import AppMessage from "../components/AppMessage.vue";

const route = useRoute();
const router = useRouter();
const email = ref(typeof route.query.email === "string" ? route.query.email : "");
const password = ref("");
const error = ref("");
const pending = ref(false);

async function submit() {
  if (pending.value) return;
  error.value = "";
  pending.value = true;
  try {
    const user = await api<User>("/login", {
      method: "POST",
      body: JSON.stringify({ email: email.value.trim().toLowerCase(), password: password.value }),
    });
    setUser(user);
    password.value = "";
    const target = route.query.redirect;
    // Возвращаем только на внутренний маршрут магазина.
    await router.replace(
      typeof target === "string" && target.startsWith("/") && !target.startsWith("//")
        ? target
        : "/",
    );
  } catch (cause) {
    error.value = errorMessage(cause);
  } finally {
    pending.value = false;
  }
}
</script>

<template>
  <div class="auth-layout">
    <div class="auth-intro">
      <p class="eyebrow">Рады видеть вас снова</p>
      <h1>Всё нужное —<br />в вашей корзине.</h1>
      <p class="muted">Войдите, чтобы сохранять товары и возвращаться к ним в удобное время.</p>
    </div>
    <section class="auth-card surface" aria-labelledby="login-title">
      <h2 id="login-title">Вход в магазин</h2>
      <template v-if="session.user"
        ><p>Вы вошли как {{ session.user.email }}.</p>
        <RouterLink class="button button--primary" to="/cart"
          >Перейти в корзину</RouterLink
        ></template
      >
      <template v-else>
        <AppMessage v-if="route.query.registered === '1'" kind="success"
          >Аккаунт создан. Теперь войдите с вашим паролем.</AppMessage
        >
        <AppMessage v-if="route.query.expired === '1'" kind="info"
          >Сессия закончилась. Войдите ещё раз.</AppMessage
        >
        <p v-else-if="route.query.redirect" class="muted">
          Для этого действия нужно войти в аккаунт.
        </p>
        <form :aria-busy="pending" @submit.prevent="submit">
          <label for="login-email">Email</label>
          <input
            id="login-email"
            v-model="email"
            name="email"
            type="email"
            autocomplete="username"
            required
            maxlength="200"
            :disabled="pending"
            placeholder="you@example.ru"
          />
          <label for="login-password">Пароль</label>
          <input
            id="login-password"
            v-model="password"
            name="password"
            type="password"
            autocomplete="current-password"
            required
            :disabled="pending"
          />
          <AppMessage v-if="error">{{ error }}</AppMessage>
          <button class="button button--primary button--full" type="submit" :disabled="pending">
            {{ pending ? "Входим…" : "Войти" }}
          </button>
        </form>
        <p class="auth-switch">
          Нет аккаунта?
          <RouterLink :to="{ path: '/register', query: { redirect: route.query.redirect } }"
            >Зарегистрироваться</RouterLink
          >
        </p>
      </template>
    </section>
  </div>
</template>
