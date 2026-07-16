# syntax=docker/dockerfile:1

# --- build stage: compile the SPA -------------------------------------------
FROM node:22-alpine AS build
WORKDIR /app

# Install deps first for layer caching (needs dev deps: tsc + vite).
COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

# --- runtime stage: nginx serves the static build --------------------------
FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
