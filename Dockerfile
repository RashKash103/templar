FROM golang:1.25.5 AS build

WORKDIR /go/src/app
COPY . .

RUN go mod download
RUN go vet -v
RUN go test -v

RUN CGO_ENABLED=0 go build -o /go/bin/templar

FROM gcr.io/distroless/static-debian13:latest
WORKDIR /

COPY --from=build /go/bin/templar /
CMD ["/templar", "--input", "/input", "--templates", "/templates", "--output", "/output"]
