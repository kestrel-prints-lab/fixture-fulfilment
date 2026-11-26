# print-queue. Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
# Built from the REPO ROOT by .github/workflows/build-go.yml: the module replaces pkg/shipkit with ../../pkg/shipkit.
FROM golang:1.23 AS build
WORKDIR /src
COPY pkg/shipkit pkg/shipkit
COPY services/print-queue services/print-queue
WORKDIR /src/services/print-queue
ENV GOWORK=off CGO_ENABLED=0
RUN go build -o /out/app .

FROM gcr.io/distroless/static-debian12:nonroot
LABEL vcs.path=services/print-queue
COPY --from=build /out/app /app
USER 65532
EXPOSE 8080
ENTRYPOINT ["/app"]
