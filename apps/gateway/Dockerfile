FROM golang:1.25-alpine AS build
WORKDIR /src

COPY go.work go.work.sum* ./
COPY pkg ./pkg
COPY proto ./proto
COPY apps/gateway ./apps/gateway

WORKDIR /src/apps/gateway
RUN go build -trimpath -ldflags="-s -w" -o /out/gateway ./cmd

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/gateway /gateway
USER nonroot:nonroot
ENTRYPOINT ["/gateway"]
