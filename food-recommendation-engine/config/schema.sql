-- 1. Enable the extensions (run this once per database)
CREATE EXTENSION IF NOT EXISTS vector;

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 2. Create the tables
CREATE TABLE menu_items (
    id uuid NOT NULL DEFAULT uuid_generate_v4 (),
    name varchar NOT NULL,
    description varchar,
    price double precision NOT NULL,
    is_available boolean NOT NULL,
    category varchar,
    embedding vector (768),
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    PRIMARY KEY (id)
);

-- 3. Create an index for lightning-fast semantic searches
CREATE INDEX ON menu_items USING hnsw (embedding vector_cosine_ops)
WITH (m = 25, ef_construction = 250);

-- What they mean:
-- m (graph connections)
-- Higher = better accuracy, more RAM
-- Range: 12–48
-- 👉 Recommended: 16–32
-- ef_construction
-- Higher = better index quality (slower build)
-- 👉 Recommended: 200–400