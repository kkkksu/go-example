# Build the static binary inside the image so a host Go toolchain isn't required.
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/go-example .

FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/go-example /go-example
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/go-example"]
