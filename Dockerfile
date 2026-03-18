FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /tersemcp .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=builder /tersemcp /tersemcp
ENV PORT=8082
EXPOSE 8082
CMD ["/tersemcp"]
