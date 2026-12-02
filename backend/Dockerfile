FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
COPY profiles.sql oge.sql ./
RUN CGO_ENABLED=0 go build -trimpath -o /lecturemate .

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /lecturemate /lecturemate
USER 65532:65532
ENTRYPOINT ["/lecturemate"]
