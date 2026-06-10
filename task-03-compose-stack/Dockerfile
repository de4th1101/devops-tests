FROM python:3.12-slim

RUN groupadd -r dbuser && useradd -r -g dbuser -m dbuser

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY --chown=dbuser:dbuser app.py .

USER dbuser

# TODO: should this run as root?

EXPOSE 5000

CMD ["python", "app.py"]
