## Multi-stage distroless build (16-devops-architecture.md / 20-adr.md).
FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go.work go.work.sum* ./
COPY pkg ./pkg
COPY proto ./proto
COPY services/notification-service ./services/notification-service

WORKDIR /src/services/notification-service
RUN go build -trimpath -ldflags="-s -w" -o /out/notification-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/notification-service /notification-service
COPY --from=build /src/services/notification-service/migrations /migrations
USER nonroot:nonroot
ENTRYPOINT ["/notification-service"]
