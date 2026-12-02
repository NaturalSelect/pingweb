FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod main.go main.jpg ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/pingweb .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/pingweb /pingweb
EXPOSE 8080
ENTRYPOINT ["/pingweb"]
