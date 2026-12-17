.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1328-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1328 demo
grafico:
	./bin/ara1328 grafico assets/grafico.svg
serve:
	./bin/ara1328 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1328 grafico /tmp/ara1328-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1328-grafico-check.svg
	./bin/ara1328 demo > /dev/null
	./bin/ara1328 explore exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara1328-bin
