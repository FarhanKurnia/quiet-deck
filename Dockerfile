FROM node:24-bookworm-slim AS frontend
WORKDIR /build
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM golang:1.26-bookworm AS backend
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY server/ ./server/
RUN CGO_ENABLED=0 go build -trimpath -o /out/card-companion ./server/cmd/server

FROM scratch
WORKDIR /app
COPY --from=backend /out/card-companion /app/card-companion
COPY --from=frontend /build/dist /app/web/dist
ENV APP_ENV=production STATIC_DIR=/app/web/dist
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/card-companion"]
