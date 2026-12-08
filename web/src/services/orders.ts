import type { Order } from "../types";
// TODO(этап 11): раскомментировать импорт после реализации заказов в Go.
// import { api } from "../api";

// TODO(этап 11): включить вместе с настоящими запросами ниже.
export const ORDERS_ENABLED = false;

export async function getOrders(): Promise<Order[]> {
  // TODO(этап 11): удалить return [] и раскомментировать запрос.
  // return api<Order[]>("/orders");
  return [];
}

export async function createOrder(): Promise<Order> {
  // TODO(этап 11): удалить throw и раскомментировать запрос.
  // return api<Order>("/orders", { method: "POST" });
  // Заглушка не создаёт фиктивный заказ и не очищает настоящую корзину.
  throw new Error("Оформление заказов пока недоступно. Товары сохранены в корзине.");
}
