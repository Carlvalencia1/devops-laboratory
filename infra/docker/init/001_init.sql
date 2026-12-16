CREATE TABLE IF NOT EXISTS venues (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT NOT NULL,
    city          TEXT NOT NULL,
    municipality  TEXT NOT NULL,
    capacity      INTEGER NOT NULL CHECK (capacity > 0),
    price         NUMERIC(12,2) NOT NULL CHECK (price >= 0),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO venues (name, city, municipality, capacity, price) VALUES
    ('Salón Jardín Real', 'Bogotá', 'Usaquén', 150, 25000.00),
    ('Terraza Mirador',   'Bogotá', 'Chapinero', 80, 18000.00),
    ('Hacienda San José', 'Bogotá', 'La Calera', 200, 32000.00);