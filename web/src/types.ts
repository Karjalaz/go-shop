// Все цены и суммы в API — целые числа копеек.
export interface Product {
  id: number;
  title: string;
  price: number;
  stock: number;
}

export interface User {
  id: number;
  email: string;
}

export interface CartItem {
  product_id: number;
  title: string;
  price: number;
  // В текущем Go API поле называется quantity, а не qty из примера ТЗ.
  quantity: number;
}

// Контракт заказов из этапа 11 ТЗ. После реализации API сверить JSON-поля.
export interface OrderItem {
  product_id: number;
  title: string;
  price: number;
  qty: number;
}

export interface Order {
  id: number;
  total: number;
  created_at: string;
  items: OrderItem[];
}
