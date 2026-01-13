-- This file gets run automatically by the Postgres image when the container is first created
-- Feel free to add initial seeded data here or from the go server as you see fit
-- Seed data can be found in db/products.json

CREATE TABLE IF NOT EXISTS products
(
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    species TEXT NOT NULL,
    origin_country TEXT NOT NULL,
    production_method TEXT NOT NULL,
    price_per_tonne INTEGER NOT NULL,
    supplier_name TEXT NOT NULL,
    certification TEXT NOT NULL,
    is_deleted BOOL DEFAULT false
);


CREATE INDEX IF NOT EXISTS idx_products_name
    ON products (name);

INSERT INTO products (
    id, name, species, origin_country, production_method, price_per_tonne, supplier_name, certification
) VALUES
      ('P001', 'Frozen Prawns 16/20', 'Prawn', 'India', 'aquaculture', 1850, 'BlueWave Foods', 'ASC'),
      ('P002', 'Atlantic Cod Fillet', 'Cod', 'Iceland', 'wild', 2150, 'Nordic Sea Co', 'MSC'),
      ('P003', 'Smoked Salmon Slices', 'Salmon', 'Scotland', 'aquaculture', 3200, 'Highland Smokehouse', 'ASC'),
      ('P004', 'Haddock Portions', 'Haddock', 'Norway', 'wild', 2050, 'Fjord Fisheries', 'MSC'),
      ('P005', 'Canned Tuna CHUNK', 'Tuna', 'Thailand', 'wild', 1450, 'Siam Oceanic', 'None'),
      ('P006', 'Mussels Vac-Pack', 'Mussel', 'Netherlands', 'aquaculture', 950, 'Delta Shellfish', 'ASC')
    ON CONFLICT (id) DO NOTHING;