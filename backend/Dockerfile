FROM golang:1.25-alpine AS base

FROM base AS development

WORKDIR /app

# air CLI for auto-reloading
RUN go install github.com/air-verse/air@latest

COPY go.mod go.sum ./

# dependencies
RUN go mod download

# Start air for live reloading
CMD ["air"]

FROM base AS builder

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download

COPY . .

# Build the application
# Turn off CGO to ensure static binaries
RUN CGO_ENABLED=0 go build -o ./tmp/main ./cmd/main.go


FROM scratch AS production

WORKDIR /prod

COPY --from=builder /build/tmp/main ./

#EXPOSE 8080

CMD ["/prod/main"]


