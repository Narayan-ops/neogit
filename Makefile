.PHONY: build-linux build-windows build-all test ai-start web-start clean

# Build for Linux
build-linux:
	GOOS=linux GOARCH=amd64 go build -o dist/neogit ./cmd/neogit

# Build for Windows
build-windows:
	GOOS=windows GOARCH=amd64 go build -o dist/neogit.exe ./cmd/neogit

# Build for both platforms
build-all: build-linux build-windows

# Run tests
test:
	go test ./...

# Start AI service
ai-start:
	cd ai && ../venv/bin/uvicorn main:app --port 7700 --reload

# Start web dashboard
web-start:
	cd web && npm run dev

# Install Go dependencies
deps:
	go mod download
	go mod tidy

# Install AI dependencies
ai-deps:
	./venv/bin/pip install -r ai/requirements.txt

# Install web dependencies
web-deps:
	cd web && npm install

# Clean build artifacts
clean:
	rm -rf dist/
	cd web && rm -rf node_modules/ dist/

# Format Go code
fmt:
	go fmt ./...

# Run Go linter
lint:
	golangci-lint run

# Development build (current platform)
dev:
	go build -o neogit ./cmd/neogit
