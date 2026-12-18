.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1928-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1928 demo
grafico:
	./bin/ara1928 grafico assets/grafico.svg
serve:
	./bin/ara1928 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1928 grafico /tmp/ara1928-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1928-grafico-check.svg
	./bin/ara1928 demo > /dev/null
	./bin/ara1928 tasting exemplo/origins.json > /dev/null
clean:
	rm -f bin/.ara1928-bin
