## Multi-stage distroless build (16-devops-architecture.md / 20-adr.md).
FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go.work go.work.sum* ./
COPY pkg ./pkg
COPY proto ./proto
COPY services/payment-service ./services/payment-service

WORKDIR /src/services/payment-service
RUN go build -trimpath -ldflags="-s -w" -o /out/payment-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/payment-service /payment-service
COPY --from=build /src/services/payment-service/migrations /migrations
USER nonroot:nonroot
ENTRYPOINT ["/payment-service"]
