<script setup lang="ts">
import { ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { api, errorMessage } from "../api";
import { session } from "../session";
import AppMessage from "../components/AppMessage.vue";

const route = useRoute();
const router = useRouter();
const email = ref("");
const password = ref("");
const error = ref("");
const pending = ref(false);

async function submit() {
  if (pending.value) return;
  error.value = "";
  // Go проверяет байты, а не число символов: кириллица занимает несколько байт.
  const bytes = new TextEncoder().encode(password.value).length;
  if (bytes < 8 || bytes > 72) {
    error.value =
      "Пароль должен занимать от 8 до 72 байт. Для латинских букв это от 8 до 72 символов.";
    return;
  }
  pending.value = true;
  const normalizedEmail = email.value.trim().toLowerCase();
  try {
    await api("/register", {
      method: "POST",
      body: JSON.stringify({ email: normalizedEmail, password: password.value }),
    });
    password.value = "";
    // Регистрация не устанавливает cookie: следующий шаг — отдельный вход.
    await router.push({
      path: "/login",
      query: { registered: "1", email: normalizedEmail, redirect: route.query.redirect },
    });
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
      <p class="eyebrow">Ваш уголок магазина</p>
      <h1>Хорошие вещи<br />начинаются с малого.</h1>
      <p class="muted">Создайте аккаунт, чтобы у вашей корзины появился свой дом.</p>
    </div>
    <section class="auth-card surface" aria-labelledby="register-title">
      <h2 id="register-title">Регистрация</h2>
      <template v-if="session.user"
        ><p>Вы уже вошли как {{ session.user.email }}.</p>
        <RouterLink class="button button--primary" to="/">Перейти в каталог</RouterLink></template
      >
      <template v-else>
        <form :aria-busy="pending" @submit.prevent="submit">
          <label for="register-email">Email</label>
          <input
            id="register-email"
            v-model="email"
            name="email"
            type="email"
            autocomplete="username"
            required
            maxlength="200"
            :disabled="pending"
            placeholder="you@example.ru"
          />
          <label for="register-password">Пароль</label>
          <input
            id="register-password"
            v-model="password"
            name="password"
            type="password"
            autocomplete="new-password"
            required
            maxlength="72"
            aria-describedby="password-hint"
            :disabled="pending"
          />
          <p id="password-hint" class="field-hint">
            От 8 до 72 латинских букв, цифр или знаков. Можно использовать кириллицу; её символы
            занимают больше места.
          </p>
          <AppMessage v-if="error">{{ error }}</AppMessage>
          <button class="button button--primary button--full" type="submit" :disabled="pending">
            {{ pending ? "Создаём аккаунт…" : "Создать аккаунт" }}
          </button>
        </form>
        <p class="auth-switch">
          Уже есть аккаунт?
          <RouterLink :to="{ path: '/login', query: { redirect: route.query.redirect } }"
            >Войти</RouterLink
          >
        </p>
      </template>
    </section>
  </div>
</template>
