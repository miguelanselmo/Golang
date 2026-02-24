ENV ?= local
LOWER_ENV = `echo $(ENV) | tr A-Z a-z`

LDFLAGS_PATH=git.worten.net/digital/backend/wrcintegrationlayer/internal/
BUILD_FLAGS ?= -ldflags "-X ${LDFLAGS_PATH}runtime.version=$(shell git rev-parse --short HEAD)"

METRICS_URL ?= http://localhost:9091

#RUN COMMANDS
run-wrcsalesordero3: 
	ENV=${LOWER_ENV} WRT_METRICS_CORRELATION_ID=local WRT_SYSTEM=wrcintlayer WRT_COMPONENT=wrcintlayer WRT_METRICS_PUSHGW_URL=${METRICS_URL} go run cmd/wrcsalesordero3.go

run-wrcsalespostransactions:
	ENV=${LOWER_ENV} WRT_METRICS_CORRELATION_ID=local WRT_SYSTEM=wrcintlayer WRT_COMPONENT=wrcintlayer WRT_METRICS_PUSHGW_URL=${METRICS_URL} go run cmd/export-wrc-sales-transactions/wrcsalespostransactions.go

#BUILD COMMANDS
build_pipeline:
	@echo "----Starting build app----"
	go build -o build/wrcsalesordero3 cmd/wrcsalesordero3.go
	                                          
	go build -o build/wrcsalespostransactions cmd/export-wrc-sales-pos-transactions/wrcsalespostransactions.go
	cp -r ./config build/config

#DEPENDECY COMMANDS
install:
	echo "=== Installing dependencies ==="
	GOPRIVATE="g*.worten.net" go mod vendor
	echo "Done"

#TEST COMMANDS
lint:
	@echo "=== Checking code ==="
	golangci-lint run --timeout=30m --modules-download-mode=vendor

test-integration: 
	ENV=local WRT_SYSTEM=wrcintlayer WRT_COMPONENT=wrcintlayer $(MAKE) qtest-integration

qtest-integration: 
	@echo "=== Running integration tests ==="
	@go test -mod=vendor -tags=integration -failfast -coverprofile=test.cover ./...
	@go tool cover -func=test.cover
	@rm -f test.cover

oracle-setUP:
	docker run -d -p 1521:1521 --name oracle oraclelinux:8.3
	docker start oracle
