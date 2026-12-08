import { api } from "../api";
import type { CartItem } from "../types";

export const getCart = () => api<CartItem[]>("/cart");

export function addToCart(productID: number): Promise<void> {
  // Не передаём цену: сервер берёт её из products.
  return api("/cart", {
    method: "POST",
    body: JSON.stringify({ product_id: productID, quantity: 1 }),
  });
}

export function setCartQuantity(productID: number, quantity: number): Promise<void> {
  return api(`/cart/${productID}`, {
    method: "PATCH",
    body: JSON.stringify({ quantity }),
  });
}

export const removeFromCart = (productID: number) =>
  api(`/cart/${productID}`, { method: "DELETE" });
