FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build

WORKDIR /source
ENV GOWORK=off
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' \
    -o /out/bowtie-json-schema ./cmd/bowtie-json-schema

FROM scratch
COPY --from=build /out/bowtie-json-schema /bowtie-json-schema
USER 65532:65532
ENTRYPOINT ["/bowtie-json-schema"]
