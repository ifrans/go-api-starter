FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY common ./common
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/api .

FROM alpine:3.23
WORKDIR /app
COPY --from=build /out/api ./api
COPY manifest/config/config*.yaml ./manifest/config/
USER 65532:65532
ENV APP_ADDR=:8888
EXPOSE 8888
ENTRYPOINT ["/app/api"]
