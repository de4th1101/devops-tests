# TODO: This is a single-stage build — it works but ships everything including dev deps.
# Your job: convert this to a multi-stage build.
# Hint: think about what the final image actually needs to RUN the app (not build it).

FROM node:20-alpine AS builder

WORKDIR /build

COPY package*.json ./

COPY app.js ./
# TODO: this installs ALL deps including devDependencies — fix it for production
RUN npm install --omit=dev && npm cache clean --force

# TODO: the app runs as root right now — is that a good idea?

FROM node:20-alpine

WORKDIR /app

COPY --from=builder /build /app
#COPY --from=builder /build/node_modules ./app/node_modules
#COPY --from=builder /build/app.js ./app/app.js

EXPOSE 3000

USER node

# TODO: add a HEALTHCHECK instruction
# Hint: check what endpoint the app already exposes for this purpose

HEALTHCHECK --interval=30s --timeout=3s \
  CMD wget -qO- http://localhost:3000/health || exit 1

CMD ["node", "app.js"]
