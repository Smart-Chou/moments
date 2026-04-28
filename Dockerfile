# syntax=docker/dockerfile:1
FROM node:20-alpine AS front
WORKDIR /app
RUN npm install -g pnpm@10.10.0 --registry=https://mirrors.cloud.tencent.com/npm/
COPY front/package.json front/pnpm-lock.yaml front/pnpm-workspace.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store \
    pnpm install --registry=https://mirrors.cloud.tencent.com/npm/
COPY front/. .
RUN pnpm run generate

FROM golang:1.23-alpine AS backend
ARG VERSION
ARG COMMIT_ID
ENV GOPROXY="https://mirrors.cloud.tencent.com/go/" \
    CGO_ENABLED=0
WORKDIR /app
RUN apk add --no-cache tzdata
COPY backend/go.mod backend/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
COPY backend/. .
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod tidy
COPY --from=front /app/.output/public /app/public
RUN --mount=type=cache,target=/root/go/pkg/mod \
    go install github.com/swaggo/swag/cmd/swag@latest && \
    swag init
RUN go build -tags prod -ldflags="-s -w -X main.version=${VERSION} -X main.commitId=${COMMIT_ID}" -o /app/moments

FROM scratch
WORKDIR /app/data
ENV PORT=3000 \
    TZ=Asia/Shanghai
COPY --from=backend /usr/share/zoneinfo/Asia/Shanghai /usr/share/zoneinfo/Asia/Shanghai
COPY --from=backend /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=backend /app/moments /app/moments
EXPOSE 3000
ENTRYPOINT ["/app/moments"]
