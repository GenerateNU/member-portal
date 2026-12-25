FROM --platform=linux/amd64 golang:1.27-alpine AS build
WORKDIR /src
COPY . .
# No `go mod download`: it would also fetch dev-only tools (air). `go build` fetches what it needs.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# distroless/static ships CA certificates, needed for Supabase, the portal API and TLS to Postgres.
FROM --platform=linux/amd64 gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
ENV PORT=8080 APP_ENV=production
EXPOSE 8080
ENTRYPOINT ["/api"]
