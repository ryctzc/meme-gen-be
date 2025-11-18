.PHONY: swagger
swagger:
	@echo "Generating Swagger documentation..."
	@SWAG_PATH=$$(go env GOPATH)/bin/swag; \
	if [ ! -f "$$SWAG_PATH" ]; then \
		echo "Installing swag..."; \
		go install github.com/swaggo/swag/cmd/swag@latest; \
	fi; \
	$$SWAG_PATH init
	@echo "Swagger docs generated successfully!"

.PHONY: run
run:
	@go run main.go

.PHONY: build
build:
	@go build -o meme-gen-be .

.PHONY: tidy
tidy:
	@go mod tidy

