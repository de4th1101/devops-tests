# TODO: This is a single-stage build — it works but ships everything including dev deps.
# Your job: convert this to a multi-stage build.
# Hint: think about what the final image actually needs to RUN the app (not build it).

FROM node:20

WORKDIR /app

COPY package*.json ./

# TODO: this installs ALL deps including devDependencies — fix it for production
RUN npm install

COPY . .

# TODO: the app runs as root right now — is that a good idea?

EXPOSE 3000

# TODO: add a HEALTHCHECK instruction
# Hint: check what endpoint the app already exposes for this purpose

CMD ["node", "app.js"]
