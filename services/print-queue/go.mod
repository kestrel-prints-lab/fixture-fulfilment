module github.com/kestrel-prints-lab/fixture-fulfilment/services/print-queue

go 1.23

require (
	github.com/go-chi/chi/v5 v5.2.1
	github.com/kestrel-prints-lab/fixture-fulfilment/pkg/shipkit v0.0.0
)

replace github.com/kestrel-prints-lab/fixture-fulfilment/pkg/shipkit => ../../pkg/shipkit
