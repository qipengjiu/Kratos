GOHOSTOS  := $(shell go env GOHOSTOS)
GOPATH    := $(shell go env GOPATH)
VERSION   := $(shell git describe --tags --always 2>/dev/null || echo "dev")

.PHONY: init
# init env
init:
	go install github.com/google/wire/cmd/wire@latest
	go install github.com/bufbuild/buf/cmd/buf@latest

.PHONY: api
# generate api proto (all services share the same api/ directory)
api:
	buf generate --template buf.gen.yaml

.PHONY: config
# generate config proto for all services under app/service/*
config:
	@for dir in app/service/*/; do \
		target="$${dir}internal/conf"; \
		if [ -f "$${target}/conf.proto" ]; then \
			echo "Generating $${target}/conf.pb.go ..."; \
			pushd "$${dir}" > /dev/null && buf generate --template ../../buf.gen.service.yaml && popd > /dev/null || exit 1; \
		fi; \
	done

.PHONY: wire
# regenerate wire_gen.go for all services
wire:
	@for dir in app/service/*/cmd/; do \
		if [ -d "$${dir}" ]; then \
			echo "Running wire in $${dir} ..."; \
			pushd "$${dir}" > /dev/null && wire . || exit 1; \
			popd > /dev/null; \
		fi; \
	done

.PHONY: tidy
# go mod tidy for all modules
tidy:
	go mod tidy

.PHONY: build
# build
build:
	mkdir -p bin/ && go build -ldflags "-X main.Version=$(VERSION)" -o ./bin/server ./app/service/user/cmd/

.PHONY: generate
# generate all
generate:
	make api
	make config
	make wire
	make tidy

.PHONY: all
# generate all + build
all:
	make generate
	make build

# show help
help:
	@echo ''
	@echo 'Usage:'
	@echo ' make [target]'
	@echo ''
	@echo 'Targets:'
	@awk '/^[a-zA-Z\-\_0-9]+:/ { \
		helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[36m%-22s\033[0m %s\n", helpCommand,helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
