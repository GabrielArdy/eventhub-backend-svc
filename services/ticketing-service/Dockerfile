## Multi-stage distroless build (16-devops-architecture.md / 20-adr.md).
FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go.work go.work.sum* ./
COPY pkg ./pkg
COPY proto ./proto
COPY services/ticketing-service ./services/ticketing-service

WORKDIR /src/services/ticketing-service
RUN go build -trimpath -ldflags="-s -w" -o /out/ticketing-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ticketing-service /ticketing-service
COPY --from=build /src/services/ticketing-service/migrations /migrations
USER nonroot:nonroot
ENTRYPOINT ["/ticketing-service"]
