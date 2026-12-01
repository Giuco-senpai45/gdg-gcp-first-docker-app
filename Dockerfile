# Stage 1: build with the full Go toolchain
FROM golang:1.27 AS build
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /server .

# Stage 2: ship only the static binary
FROM gcr.io/distroless/static-debian12
COPY --from=build /server /server
CMD ["/server"]
