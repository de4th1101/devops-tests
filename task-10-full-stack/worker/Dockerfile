# TODO: apply all hardening from previous tasks
# Requirements:
#   - non-root user
#   - no dev deps in final image
#   - consider multi-stage if build steps are needed

FROM python:3.13-slim AS builder

ENV PYTHONDONTWRITEBYTECODE=1

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY worker.py .

FROM gcr.io/distroless/python3-debian13

#WORKDIR /app

COPY --from=builder /usr/local/lib/python3.13/site-packages /usr/local/lib/python3.13/site-packages
COPY . /app
# TODO: add non-root user
 WORKDIR /app

ENV PYTHONPATH=/usr/local/lib/python3.13/site-packages

USER nonroot:nonroot

#CMD ["worker.py"]
ENTRYPOINT ["python3", "worker.py"]
