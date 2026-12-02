FROM golang:1.26 AS build
WORKDIR /app/Reseau

COPY Reseau/go.mod Reseau/go.sum ./
RUN go mod download
COPY Reseau/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /serveur-reseau ./cmd/server

FROM gcr.io/distroless/base-debian12
COPY --from=build /serveur-reseau /serveur-reseau
EXPOSE 50052
ENTRYPOINT ["/serveur-reseau"]
