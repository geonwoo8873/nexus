FROM golang:1.27.4-alpine3.23 AS build

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server .

#-------------------------------[Multi-stage Build]-----------------------------------------

FROM alpine:3.23 AS Dev

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=build /out/server ./server

EXPOSE 30010

ENTRYPOINT ["/app/server"]

#-------------------------------[Multi-stage Build]-----------------------------------------

FROM alpine:3.23 AS Release

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=build /out/server ./server

USER 65532:65532

EXPOSE 30010

ENTRYPOINT ["/app/server"]

#### 이미지 태그와 버전간 빌드 및 소요 시간 비교
# 1. golang:alpine3.23 + FROM alpine:3.23 AS final => image = 14.9sec / 978.67MB
# 2. golang:1.27.4-alpine3.23 + alpine:3.23 final => image = 29.1sec / 34.92MB