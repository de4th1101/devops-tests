import os
from flask import Flask, jsonify, request

app = Flask(__name__)


@app.route("/health")
def health():
    return jsonify({"status": "ok"})


@app.route("/api/data")
def data():
    real_ip = request.headers.get("X-Real-IP", request.remote_addr)
    return jsonify({
        "message": "Hello from the backend",
        "client_ip": real_ip,
        "via_proxy": "X-Forwarded-For" in request.headers,
    })


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5000)
