import psycopg2
import os

print("Connecting to PostgreSQL using PAM...")

conn = psycopg2.connect(
    host="db",
    port=5432,
    database="company_db",
    user="svc_reporting",
    password=os.getenv("DB_PASSWORD", "LabPass123!")
)

print("Authentication successful!")

cur = conn.cursor()

cur.execute("SELECT * FROM employees")

rows = cur.fetchall()

for row in rows:
    print(row)

cur.close()
conn.close()