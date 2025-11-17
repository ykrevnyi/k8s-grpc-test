# Docker image configuration
REGISTRY := ykrevnyi969/grpc-test
TAG := 0.2.0
GRPC_SERVER_IMAGE := $(REGISTRY):server-$(TAG)
HTTP_CLIENT_IMAGE := $(REGISTRY):client-$(TAG)
DOCKER_PLATFORM ?= linux/amd64
DOCKER_BUILDX_BUILDER := grpc-test-builder

.PHONY: all
all: build

.PHONY: build
build: build-grpc-server build-http-client

.PHONY: build-grpc-server
build-grpc-server:
	@echo "Building gRPC server image for $(DOCKER_PLATFORM)..."
	@docker buildx create --name $(DOCKER_BUILDX_BUILDER) --use 2>/dev/null || docker buildx use $(DOCKER_BUILDX_BUILDER)
	@docker buildx build --platform=$(DOCKER_PLATFORM) \
		-t $(GRPC_SERVER_IMAGE) \
		--load \
		grpc-server/

.PHONY: build-http-client
build-http-client:
	@echo "Building HTTP client image for $(DOCKER_PLATFORM)..."
	@docker buildx create --name $(DOCKER_BUILDX_BUILDER) --use 2>/dev/null || docker buildx use $(DOCKER_BUILDX_BUILDER)
	@docker buildx build --platform=$(DOCKER_PLATFORM) \
		-t $(HTTP_CLIENT_IMAGE) \
		--load \
		http-client/

.PHONY: push
push: push-grpc-server push-http-client

.PHONY: push-grpc-server
push-grpc-server:
	@echo "Pushing gRPC server image..."
	docker push $(GRPC_SERVER_IMAGE)

.PHONY: push-http-client
push-http-client:
	@echo "Pushing HTTP client image..."
	docker push $(HTTP_CLIENT_IMAGE)

.PHONY: build-push
build-push: build push

.PHONY: deploy
deploy:
	kubectl apply -f k8s/namespace.yaml
	kubectl apply -f k8s/grpc-server.yaml
	kubectl apply -f k8s/http-client.yaml

