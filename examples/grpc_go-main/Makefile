#---------- Build and Install ----------
install:
	go mod init ${PROJECT_PATH}
	@echo "=== Installing dependencies ==="
	GOPRIVATE="g*.worten.net" GONOSUMDB="g*.worten.net" GONOPROXY="g*.worten.net" go mod vendor
	@echo "Done"

update:
	@echo "=== Installing dependencies ==="
	GOPRIVATE="g*.worten.net" GONOSUMDB="g*.worten.net" GONOPROXY="g*.worten.net" go mod tidy
	GOPRIVATE="g*.worten.net" GONOSUMDB="g*.worten.net" GONOPROXY="g*.worten.net" go mod vendor
	@echo "Done"

clean:
	rm -f "go.mod"
	rm -f "go.sum"
	rm -rfv vendor/*
	
clean-install:
	make clean
	make install

build-api:
	@make echo-env
	@rm -rf build
	@echo "=== Building Api ==="
	@CGO_ENABLED=0 go build -mod=vendor -a -o build/api "./main.go"
	@echo "=== api build done ==="
	@echo ""

#---------- Run ----------
run-api:
	@go run main.go -mod=vendor

#---------- Docker (local) ----------
docker-compose-up:
	@echo "Running all images"
	@docker-compose -f "docker-compose.yml" up --build --force-recreate

docker-compose-down:
	@docker-compose -f "docker-compose.yml" down


#---------- Protoc ----------
build-protoc:
	@echo "=== Generating proto files ==="
	@protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/user.proto
	@echo "=== proto files generated ==="
	@echo ""

