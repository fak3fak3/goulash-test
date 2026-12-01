FROM golang:1.26.2-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/api .

FROM alpine:3.23
COPY --from=build /out/api /usr/local/bin/api
USER 65534:65534
ENTRYPOINT ["api"]
