FROM golang:1.24.5-alpine@sha256:daae04ebad0c21149979cd8e9db38f565ecefd8547cf4a591240dc1972cf1399 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY *.go ./
COPY migrations migrations
COPY dashboard dashboard
COPY vendor vendor
RUN CGO_ENABLED=0 go build -mod=vendor -trimpath -o /notifyctl .
FROM scratch
COPY --from=build /notifyctl /notifyctl
USER 65532:65532
ENTRYPOINT ["/notifyctl"]
