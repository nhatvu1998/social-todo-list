FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Ngày 8: đổi CMD để build từng service (--build-arg CMD=gateway)
ARG CMD=api
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/${CMD}

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app
EXPOSE 8080
# distroless không có shell hay curl, nên binary tự kiểm tra chính nó
HEALTHCHECK --interval=5s --timeout=3s --retries=10 CMD ["/app", "healthcheck"]
ENTRYPOINT ["/app"]
