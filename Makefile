.PHONY: run test bench web serve

run:
	go run ./cmd/falling-sand

test:
	go test ./...

bench:
	go test ./internal/sim -run '^$$' -bench .

# Build the browser version into dist/.
web:
	mkdir -p dist
	GOOS=js GOARCH=wasm go build -trimpath -ldflags '-s -w' -o dist/falling-sand.wasm ./cmd/falling-sand
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" web/index.html dist/

serve: web
	python3 -m http.server --directory dist 8080
