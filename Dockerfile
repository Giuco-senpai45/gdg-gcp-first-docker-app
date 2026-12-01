FROM golang:1.27
WORKDIR /app

# What changes least goes first: the module files, then the downloads.
COPY go.* ./
RUN go mod download

# The source changes most, so it comes last.
COPY . .
RUN go build -o server .
CMD ["./server"]
