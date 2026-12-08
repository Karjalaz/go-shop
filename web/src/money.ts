const formatter = new Intl.NumberFormat("ru-RU", {
  style: "currency",
  currency: "RUB",
});

export function rub(kopecks: number): string {
  return formatter.format(kopecks / 100);
}
