.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1000-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1000 demo
grafico:
	./bin/ara1000 grafico assets/grafico.svg
serve:
	./bin/ara1000 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1000 grafico /tmp/ara1000-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1000-grafico-check.svg
	./bin/ara1000 demo > /dev/null
	./bin/ara1000 analyze exemplo/leituras.json > /dev/null
clean:
	rm -f bin/.ara1000-bin
