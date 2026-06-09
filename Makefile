dpl ?= deploy.env
include $(dpl)
export $(shell sed 's/=.*//' $(dpl))

.PHONY: compile

help: ## This help.
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help

SOURCE=$(shell find . -iname "*.go")
BINFILE=microsite
VERSION := $(git_describe)
SERVICE_NAME=$(BINFILE)

git_commit := $(shell git rev-list -1 HEAD)
git_describe := $(shell git describe $(git_commit))

define ld_flags
endef

install: ## Install
	go get ./...

compile: 
	go build -o $(BINFILE)

clean: ## Clean workspace
	go clean
	rm ${BINFILE} || true
	rm coverage.out || true

# DOCKER TASKS
build: ## Build the rest app
	DOCKER_BUILDKIT=1 \
	docker build \
	--secret id=netrc,src=$(HOME)/.netrc \
	-t $(DOCKER_REPO)/$(SERVICE_NAME):$(VERSION) \
	.

publish: ## Publish the rest app
	docker push $(DOCKER_REPO)/$(SERVICE_NAME):$(VERSION)

run:
	go run .

lint: ## Lint code
	go-critic check ./... || true

debug-test: ## Debug test with dlv
	dlv test -- -test.v

debug: ## Debug with dlv
	dlv debug . --continue --headless --accept-multiclient --listen 127.0.0.1:36666 -- server

test-debug: ## Debug a test
	dlv test .

connect: ## Connect to debug
	dlv connect 127.0.0.1:36666

test: ## Run tests
	go test \
	-failfast \
	-race ./... -v

test-watch: ## Watch tests
	gotestsum \
	--watch \
	-- \
	-failfast \
	./...

cover: ## Run covarage
	go test -coverprofile=coverage.out
	go tool cover -func=coverage.out
	@rm coverage.out

.PHONY: run
