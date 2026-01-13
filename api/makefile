.PHONY: build run clean api swagger

IMAGE_NAME := oo-api

build:
	docker build -t $(IMAGE_NAME) .

api:
	go run ./cmd

run:
	docker run --rm -p 8080:8080 $(IMAGE_NAME)

clean:
	docker rmi $(IMAGE_NAME) || true

swagger:
	export GOFLAGS="-mod=mod" && swag init --output ./docs --generalInfo ./cmd/main.go --parseInternal --parseDependency && export GOFLAGS="-mod=vendor"