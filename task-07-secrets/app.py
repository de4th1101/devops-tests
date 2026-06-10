import os
from flask import Flask, jsonify
import psycopg2

app = Flask(__name__)


def get_db():
    return psycopg2.connect(
        host=os.environ["DB_HOST"],
        dbname=os.environ["DB_NAME"],
        user=os.environ["DB_USER"],
        password=os.environ["DB_PASS"],
    )


@app.route("/health")
def health():
    return jsonify({"status": "ok"})


@app.route("/secret-data")
def secret_data():
    conn = get_db()
    cur = conn.cursor()
    cur.execute("SELECT secret_value FROM secrets LIMIT 1;")
    row = cur.fetchone()
    cur.close()
    conn.close()
    return jsonify({"secret": row[0] if row else None})


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5000)
