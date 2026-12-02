FROM golang:1.26 AS build
WORKDIR /app/Agence

COPY Agence/go.mod Agence/go.sum ./
RUN go mod download
COPY Agence/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /api-agence ./cmd/server

FROM gcr.io/distroless/base-debian12
COPY --from=build /api-agence /api-agence
EXPOSE 8080
ENTRYPOINT ["/api-agence"]
