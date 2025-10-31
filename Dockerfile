# Build stage
FROM golang:1.22-bookworm AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/pokedex .

# Runtime stage
FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /app/pokedex /usr/local/bin/pokedex
EXPOSE 8080
ENV SERVER_ADDR=:8080
ENV CACHE_TTL_SECONDS=300
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/pokedex"]


