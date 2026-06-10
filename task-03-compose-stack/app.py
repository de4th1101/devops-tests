import os
import json
import redis
import psycopg2
from flask import Flask, jsonify

app = Flask(__name__)

REDIS_HOST = os.environ["REDIS_HOST"]
REDIS_PORT = int(os.environ.get("REDIS_PORT", 6379))

DB_HOST = os.environ["DB_HOST"]
DB_NAME = os.environ["DB_NAME"]
DB_USER = os.environ["DB_USER"]
DB_PASS = os.environ["DB_PASS"]

cache = redis.Redis(host=REDIS_HOST, port=REDIS_PORT, decode_responses=True)


def get_db():
    return psycopg2.connect(
        host=DB_HOST, dbname=DB_NAME, user=DB_USER, password=DB_PASS
    )


@app.route("/health")
def health():
    return jsonify({"status": "ok"})


@app.route("/users")
def users():
    cached = cache.get("users")
    if cached:
        return jsonify({"source": "cache", "data": json.loads(cached)})

    conn = get_db()
    cur = conn.cursor()
    cur.execute("SELECT id, name FROM users ORDER BY id;")
    rows = [{"id": r[0], "name": r[1]} for r in cur.fetchall()]
    cur.close()
    conn.close()

    cache.setex("users", 30, json.dumps(rows))
    return jsonify({"source": "db", "data": rows})


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5000)
