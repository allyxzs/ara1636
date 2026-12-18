.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1636-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1636 demo
grafico:
	./bin/ara1636 grafico assets/grafico.svg
serve:
	./bin/ara1636 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1636 grafico /tmp/ara1636-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1636-grafico-check.svg
	./bin/ara1636 demo > /dev/null
	./bin/ara1636 analyze exemplo/entrada.json > /dev/null
clean:
	rm -f bin/.ara1636-bin
