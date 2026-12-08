FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/api ./cmd/server && CGO_ENABLED=0 go build -trimpath -o /out/db-migrate ./cmd/migrate

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/ /usr/local/bin/
COPY migrations/ ./migrations/
ENV GIN_MODE=release
USER 65532:65532
EXPOSE 8080
CMD ["api"]
