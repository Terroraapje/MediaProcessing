CREATE TABLE jobs (
  id BIGSERIAL PRIMARY KEY,
  status TEXT NOT NULL,
  input_url TEXT NOT NULL,
  output_url TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);