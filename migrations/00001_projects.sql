-- +goose Up
CREATE TABLE projects (
    id integer GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL CHECK (length(trim(name)) > 0)
);

-- +goose Down
DROP TABLE projects;
