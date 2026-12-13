CREATE TABLE IF NOT EXISTS events_sink_a (
  id BIGINT PRIMARY KEY,
  pipeline TEXT NOT NULL,
  key TEXT NOT NULL,
  seq BIGINT NOT NULL,
  payload TEXT NOT NULL,
  created_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS events_sink_b (
  id BIGINT PRIMARY KEY,
  pipeline TEXT NOT NULL,
  key TEXT NOT NULL,
  seq BIGINT NOT NULL,
  payload TEXT NOT NULL,
  created_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS events_sink_c (
  id BIGINT PRIMARY KEY,
  pipeline TEXT NOT NULL,
  key TEXT NOT NULL,
  seq BIGINT NOT NULL,
  payload TEXT NOT NULL,
  created_at TIMESTAMPTZ
);
