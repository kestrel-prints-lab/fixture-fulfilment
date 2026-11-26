# carriers. Generated from testenv/topology/topology.yaml by testenv/topology/generate.js. Do not edit by hand.
# Built from the REPO ROOT by .github/workflows/build-go.yml: the module replaces pkg/shipkit with ../../pkg/shipkit.
FROM golang:1.23 AS build
WORKDIR /src
COPY pkg/shipkit pkg/shipkit
COPY services/carriers services/carriers
WORKDIR /src/services/carriers
ENV GOWORK=off CGO_ENABLED=0
RUN go build -o /out/app .

FROM gcr.io/distroless/static-debian12:nonroot
LABEL vcs.path=services/carriers
COPY --from=build /out/app /app
USER 65532
EXPOSE 8080
ENTRYPOINT ["/app"]
