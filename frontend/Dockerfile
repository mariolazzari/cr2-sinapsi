# Base stage
FROM node:26-trixie-slim AS base

WORKDIR /app/frontend

# Dependencies stage
FROM base AS deps

COPY package.json package-lock.json ./

RUN npm ci --legacy-peer-deps

# Build stage
FROM base AS builder

COPY --from=deps /app/frontend/node_modules ./node_modules
COPY . .

ENV NEXT_TELEMETRY_DISABLED=1

RUN npm run build

# Runner stage
FROM node:26-trixie-slim AS runner

WORKDIR /app/frontend

ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1
ENV PORT=3000
ENV HOSTNAME=0.0.0.0

COPY --from=builder --chown=node:node /app/frontend/.next/standalone ./
COPY --from=builder --chown=node:node /app/frontend/.next/static ./.next/static
COPY --from=builder --chown=node:node /app/frontend/public ./public

USER node

EXPOSE 3000

CMD ["node", "server.js"]