FROM golang:1.26.2-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/scraper . && \
    CGO_ENABLED=0 go build -trimpath -o /out/catalog-import ./cmd/catalog-import

FROM alpine:3.23 AS scraper
RUN apk add --no-cache ca-certificates
COPY --from=build /out/scraper /usr/local/bin/scraper
USER 65534:65534
ENTRYPOINT ["scraper"]

FROM scraper AS seed
USER root
RUN apk add --no-cache postgresql-client
COPY --from=build /out/catalog-import /usr/local/bin/catalog-import
COPY seed.sh /usr/local/bin/seed-catalog
USER 65534:65534
ENTRYPOINT ["sh", "/usr/local/bin/seed-catalog"]
