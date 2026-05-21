import os
import time
import logging
import redis
import psycopg2

logging.basicConfig(level=logging.INFO, format="%(asctime)s %(message)s")
log = logging.getLogger(__name__)

REDIS_ADDR = os.environ["REDIS_ADDR"]
DATABASE_URL = os.environ["DATABASE_URL"]

redis_host, redis_port = REDIS_ADDR.split(":")
cache = redis.Redis(host=redis_host, port=int(redis_port), decode_responses=True)


def get_db():
    return psycopg2.connect(DATABASE_URL)


def ensure_table():
    conn = get_db()
    cur = conn.cursor()
    cur.execute("""
        CREATE TABLE IF NOT EXISTS jobs (
            id           SERIAL PRIMARY KEY,
            payload      TEXT NOT NULL,
            processed_at TIMESTAMPTZ DEFAULT NOW()
        )
    """)
    conn.commit()
    cur.close()
    conn.close()


def process_job(payload: str):
    log.info("Processing job: %s", payload)
    time.sleep(0.5)  # simulate work
    conn = get_db()
    cur = conn.cursor()
    cur.execute("INSERT INTO jobs (payload) VALUES (%s)", (payload,))
    conn.commit()
    cur.close()
    conn.close()
    log.info("Job done: %s", payload)


def main():
    log.info("Worker starting...")
    ensure_table()
    log.info("Listening on jobs queue...")
    while True:
        try:
            result = cache.brpop("jobs", timeout=5)
            if result:
                _, payload = result
                process_job(payload)
        except Exception as e:
            log.error("Error: %s", e)
            time.sleep(2)


if __name__ == "__main__":
    main()
