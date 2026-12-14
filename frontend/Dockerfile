# syntax=docker/dockerfile:1

# Stage 1: Install dependencies with Bun and build Nuxt 4 (Nitro node-server output).
FROM oven/bun:1-alpine AS builder

WORKDIR /app

COPY package.json bun.lock ./
RUN bun install --frozen-lockfile --ignore-scripts

COPY . .
RUN bun run postinstall && bun run build

# Stage 2: Minimal non-root Node.js runtime for Nitro server + prerendered assets.
FROM node:22-alpine AS runtime

RUN apk add --no-cache tzdata

WORKDIR /app

ENV NODE_ENV=production \
    HOST=0.0.0.0 \
    PORT=3000 \
    NUXT_GAME_API_BASE=http://backend:8080 \
    NUXT_GAME_TIMEZONE=America/Sao_Paulo \
    NUXT_REPORTS_DIRECTORY=/app/data/reports

RUN mkdir -p /app/data/reports && chown -R node:node /app

COPY --from=builder --chown=node:node /app/.output ./.output

USER node

EXPOSE 3000

CMD ["node", ".output/server/index.mjs"]
