PROJECT_PATH = Examples
PROJECT_NAME = User
ENV ?= local
LOWER_ENV = `echo $(ENV) | tr A-Z a-z`
APP_NAME = "User"
DONE = @echo "All done!!!"
BUILD_TAGS ?= musl

help:  ## show this help
	@echo "usage: make [target]"
	@echo ""
	@egrep "^(.+)\:\ .*##\ (.+)" ${MAKEFILE_LIST} | sed 's/:.*##/#/' | column -t -c 2 -s '#'


#-------------------- Install/Update --------------------
install:
	@echo "=== Installing dependencies ==="
	go mod init ${PROJECT_PATH}
	go mod tidy
	go mod vendor
	$(DONE)

update:
	@echo "=== Updating dependencies ==="
	go mod vendor
	$(DONE)

#-------------------- Clean --------------------
clean:
	rm -f "go.mod"
	rm -f "go.sum"
	rm -rfv vendor/*

clean-install:
	make clean
	make install

#-------------------- Build --------------------
build-all:
	make build-app

build-app:
	@echo "=== Building User API ==="
	@rm -rf build/UserApi	
	@mkdir -p build
	@go build -tags=musl -a -o build/UserApi user/user_api.go
	@echo "=== User API build done ==="
	@ls -lhAR build

#build-image:
#	docker build --build-arg PROJECT_NAME=$(PROJECT_NAME) --pull -t $(BUILD_IMAGE) -f misc/docker/build/Dockerfile .

	
#-------------------- Run --------------------
#COMPONENT=app $(MAKE) run
run-app:
	@go run user/user_api.go -mod=vendor


#-------------------- Test 
test:
	@echo "=== Running all tests ==="
	@ENV=${LOWER_ENV} go test ./... -v -mod=vendor -short -coverprofile=coverage.out

test-unit:
	@echo "=== Running unit tests ==="
	@ENV=${LOWER_ENV} go test -mod=vendor -tags=unit -failfast -coverprofile=test.cover ./...
	@go tool cover -func=test.cover
	@rm -f test.cover

test-integration:
	@echo "=== Running integration tests ==="
	@ENV=${LOWER_ENV} go test -mod=vendor -tags=integration -failfast -coverprofile=test.cover ./...
	@go tool cover -func=test.cover
	@rm -f test.cover

test-sonar:
	@echo "=== Running unit tests - Export report.json and coverage.out ==="
	@rm -f test.cover
	@ENV=${LOWER_ENV} go test -mod=vendor -short ./...  -json > report.json
	@ENV=${LOWER_ENV} go test -mod=vendor -short ./... -coverprofile=coverage.out


#-------------------- Build local environment --------------------
docker-compose-up:
	@echo "=== Starting local environment ==="
	docker-compose -f "docker-compose.yml" up -d --build --force-recreate --remove-orphans
	@echo "Done"

docker-compose-down:
	@echo "=== Stoping local environment ==="
	docker-compose -f "docker-compose.yml" down
	@echo "Done"

kafka-compose-topics:
	@echo "=== Create Topics for local environment ==="
	docker exec kafka_examples kafka-topics --create --topic legacy-cll-customers --bootstrap-server localhost:9092 --partitions 1 --replication-factor 1
	@echo "Done"

