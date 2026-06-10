# This image is intentionally using an outdated base — your job is to find and fix the CVEs.
# Do NOT update this file until you have completed Part 1 of the task (audit first).

FROM node:20-alpine@sha256:fb4cd12c85ee03686f6af5362a0b0d56d50c58a04632e6c0fb8363f609372293

WORKDIR /app

COPY app.js .

EXPOSE 3000

CMD ["node", "app.js"]
