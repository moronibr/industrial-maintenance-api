CREATE TABLE ordens_servico (
    id             SERIAL PRIMARY KEY,
    equipamento_id INTEGER NOT NULL REFERENCES equipamentos (id),
    descricao      TEXT NOT NULL CHECK (descricao <> ''),
    prioridade     TEXT NOT NULL DEFAULT 'media'
                   CHECK (prioridade IN ('baixa', 'media', 'alta')),
    status         TEXT NOT NULL DEFAULT 'aberta'
                   CHECK (status IN ('aberta', 'fechada')),
    aberta_em      TIMESTAMPTZ NOT NULL DEFAULT now(),
    fechada_em     TIMESTAMPTZ
);
