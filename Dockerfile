FROM golang:1.21 AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY main.go .
RUN CGO_ENABLED=0 go build -o /out/donation-service .

FROM gcr.io/distroless/static
COPY --from=builder /out/donation-service /donation-service
EXPOSE 8082
CMD ["/donation-service"]