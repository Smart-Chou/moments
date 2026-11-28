# syntax=docker/dockerfile:1
FROM node:20-alpine AS front
# 依赖源可通过 build-arg 切换：国内构建用腾讯镜像，GitHub Actions 用官方源
ARG NPM_REGISTRY=https://mirrors.cloud.tencent.com/npm/
WORKDIR /app
RUN npm install -g pnpm@10.10.0 --registry=${NPM_REGISTRY}
COPY front/package.json front/pnpm-lock.yaml front/pnpm-workspace.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store \
    pnpm install --registry=${NPM_REGISTRY}
COPY front/. .
RUN pnpm run generate

FROM golang:1.26-alpine AS backend
ARG VERSION
ARG COMMIT_ID
ARG GO_PROXY=https://mirrors.cloud.tencent.com/go/
ENV GOPROXY=${GO_PROXY} \
    CGO_ENABLED=0
WORKDIR /app
RUN apk add --no-cache tzdata git
COPY .git .git
COPY backend/go.mod backend/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
COPY backend/. .
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod tidy
# 构建时生成 commit 历史，嵌入到二进制中
RUN if [ -d .git ]; then \
        git log --format='%H|||%an|||%ae|||%ad|||%s' --date=iso -n 50 > handler/commits_raw.txt; \
    else \
        echo -n "" > handler/commits_raw.txt; \
    fi
COPY --from=front /app/.output/public /app/public
# swag 版本与 go.mod 固定版本一致：依赖已在 go mod download/tidy 时进入模块缓存，无需重新联网拉取
RUN --mount=type=cache,target=/go/pkg/mod \
    go install github.com/swaggo/swag/cmd/swag@v1.16.4 && \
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
