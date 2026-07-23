## Multi-stage distroless build (16-devops-architecture.md / 20-adr.md).
FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go.work go.work.sum* ./
COPY pkg ./pkg
COPY proto ./proto
COPY services/reporting-service ./services/reporting-service

WORKDIR /src/services/reporting-service
RUN go build -trimpath -ldflags="-s -w" -o /out/reporting-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/reporting-service /reporting-service
COPY --from=build /src/services/reporting-service/migrations /migrations
USER nonroot:nonroot
ENTRYPOINT ["/reporting-service"]
