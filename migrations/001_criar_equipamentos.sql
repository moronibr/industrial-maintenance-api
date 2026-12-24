CREATE TABLE equipamentos (
    id        SERIAL PRIMARY KEY,
    nome      TEXT NOT NULL,
    tipo      TEXT NOT NULL,
    local     TEXT NOT NULL,
    status    TEXT NOT NULL,
    criado_em TIMESTAMPTZ NOT NULL DEFAULT now()
);