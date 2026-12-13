# syntax=docker/dockerfile:1

FROM oven/bun:1-alpine AS build
WORKDIR /app

# Baked into the bundle at build time; pass --build-arg VITE_API_URL=... to override.
ARG VITE_API_URL=/api/v1
ENV VITE_API_URL=$VITE_API_URL

COPY package.json bun.lock ./
RUN bun install --frozen-lockfile

COPY . .
RUN bun run build

FROM nginx:alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
