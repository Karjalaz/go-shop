import { api } from "../api";
import type { Order } from "../types";

export function getOrders(): Promise<Order[]> {
  return api<Order[]>("/orders");
}

export function createOrder(): Promise<Order> {
  return api<Order>("/orders", { method: "POST" });
}
