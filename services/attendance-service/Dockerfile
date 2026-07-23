## Multi-stage distroless build (16-devops-architecture.md / 20-adr.md).
FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go.work go.work.sum* ./
COPY pkg ./pkg
COPY proto ./proto
COPY services/attendance-service ./services/attendance-service

WORKDIR /src/services/attendance-service
RUN go build -trimpath -ldflags="-s -w" -o /out/attendance-service ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/attendance-service /attendance-service
COPY --from=build /src/services/attendance-service/migrations /migrations
USER nonroot:nonroot
ENTRYPOINT ["/attendance-service"]
