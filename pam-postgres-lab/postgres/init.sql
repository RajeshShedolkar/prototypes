CREATE ROLE svc_reporting LOGIN;

CREATE TABLE employees (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100),
    department VARCHAR(100)
);

INSERT INTO employees (name, department)
VALUES
    ('Raj', 'Engineering'),
    ('Amit', 'Finance'),
    ('Sneha', 'Data Science');

GRANT CONNECT ON DATABASE company_db TO svc_reporting;
GRANT USAGE ON SCHEMA public TO svc_reporting;
GRANT SELECT ON employees TO svc_reporting;