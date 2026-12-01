CREATE TABLE orders (
    id UUID PRIMARY KEY,
    quantity INT NOT NULL,
    total double PRECISION NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);