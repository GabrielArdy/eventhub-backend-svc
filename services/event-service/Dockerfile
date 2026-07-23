## Multi-stage distroless build (16-devops-architecture.md / 20-adr.md).
FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go.work go.work.sum* ./
COPY pkg ./pkg
COPY proto ./proto
COPY services/event-service ./services/event-service

WORKDIR /src/services/event-service
RUN go build -trimpath -ldflags="-s -w" -o /out/event-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/event-service /event-service
COPY --from=build /src/services/event-service/migrations /migrations
USER nonroot:nonroot
ENTRYPOINT ["/event-service"]
