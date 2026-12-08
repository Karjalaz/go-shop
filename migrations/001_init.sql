CREATE TABLE users (
    id bigint generated always as identity primary key,
    email text not null unique,
    password_hash text not null,
    created_at timestamptz not null default now()
);

CREATE TABLE products (
    id bigint generated always as identity primary key,
    title text not null,
    price integer not null check (price > 0),
    stock integer not null check (stock >= 0),
    created_at timestamptz not null default now()
);

CREATE TABLE cart_items (
    user_id bigint not null references users (id),
    product_id bigint not null references products (id),
    quantity integer not null check (quantity > 0),
    PRIMARY KEY (user_id, product_id)
);

CREATE TABLE orders (
    id bigint generated always as identity primary key,
    user_id bigint not null references users (id),
    total integer not null check (total >= 0),
    created_at timestamptz not null default now()
);

CREATE INDEX orders_user_id_idx ON orders (user_id);

CREATE TABLE order_items (
    id bigint generated always as identity primary key,
    order_id bigint not null references orders (id),
    product_id bigint not null references products (id),
    title text not null,
    price integer not null check (price > 0),
    quantity integer not null check (quantity > 0)
);