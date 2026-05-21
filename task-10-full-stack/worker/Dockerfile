# TODO: apply all hardening from previous tasks
# Requirements:
#   - non-root user
#   - no dev deps in final image
#   - consider multi-stage if build steps are needed

FROM python:3.12-slim

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY worker.py .

# TODO: add non-root user

CMD ["python", "worker.py"]
