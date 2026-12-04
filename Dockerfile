FROM golang:1.26.1 AS go-build
WORKDIR /src
COPY Benkyoukai_Golang/go.mod Benkyoukai_Golang/go.sum ./
RUN --mount=type=cache,id=benkyoukai-mod,target=/go/pkg/mod go mod download
COPY Benkyoukai_Golang/cmd/server ./cmd/server
COPY Benkyoukai_Golang/internal ./internal
COPY Benkyoukai_Golang/pkg ./pkg
RUN --mount=type=cache,id=benkyoukai-mod,target=/go/pkg/mod --mount=type=cache,id=benkyoukai-go,target=/root/.cache/go-build CGO_ENABLED=0 go build -tags timetzdata -trimpath -o /out/server ./cmd/server

FROM alpine:3.24.4 AS backend
WORKDIR /app
COPY --from=go-build /out/server ./server
COPY Benkyoukai_Golang/config/config.yaml ./config/config.yaml
ENTRYPOINT ["./server"]

FROM node:22-bookworm-slim AS vue-build
WORKDIR /app
COPY Benkyoukai_vue/package*.json ./
RUN --mount=type=cache,id=benkyoukai-npm,target=/root/.npm npm ci --registry=https://registry.npmjs.org --replace-registry-host=always --fetch-retries=2 --fetch-timeout=180000 --no-audit --no-fund --loglevel=http
COPY Benkyoukai_vue/ ./
ENV VITE_AUDIO_BASE=/audio
RUN npm run build

FROM nginx:stable-alpine AS frontend
COPY docker/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=vue-build /app/dist /usr/share/nginx/html
