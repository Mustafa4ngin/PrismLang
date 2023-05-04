.PHONY: build test clean bench run

build:
	go build -o prism ./cmd/prism

test:
	go test ./... -count=1

bench:
	go test ./tests/integration/ -bench=. -benchmem

clean:
	rm -f prism
	go clean -testcache

run: build
	./prism repl

check:
	go vet ./...

loc:
	@find . -name "*.go" -not -path "./.git/*" | xargs wc -l | tail -1