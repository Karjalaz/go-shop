import { createRouter, createWebHistory } from "vue-router";
import { restoreSession, session } from "./session";

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: () => ({ top: 0 }),
  routes: [
    { path: "/", component: () => import("./pages/Catalog.vue"), meta: { title: "Каталог" } },
    {
      path: "/products/:id",
      component: () => import("./pages/Product.vue"),
      meta: { title: "Товар" },
    },
    { path: "/login", component: () => import("./pages/Login.vue"), meta: { title: "Вход" } },
    {
      path: "/register",
      component: () => import("./pages/Register.vue"),
      meta: { title: "Регистрация" },
    },
    {
      path: "/cart",
      component: () => import("./pages/Cart.vue"),
      meta: { title: "Корзина", auth: true },
    },
    {
      path: "/orders",
      component: () => import("./pages/Orders.vue"),
      meta: { title: "Заказы", auth: true },
    },
    {
      path: "/:pathMatch(.*)*",
      component: () => import("./pages/NotFound.vue"),
      meta: { title: "Страница не найдена" },
    },
  ],
});

router.beforeEach(async (to) => {
  await restoreSession();
  if (to.meta.auth && !session.user) {
    return { path: "/login", query: { redirect: to.fullPath } };
  }
  return true;
});

router.afterEach((to) => {
  document.title = `${String(to.meta.title || "Каталог")} · Магазин`;
});

export default router;
