.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1400-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1400 demo
grafico:
	./bin/ara1400 grafico assets/grafico.svg
serve:
	./bin/ara1400 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1400 grafico /tmp/ara1400-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1400-grafico-check.svg
	./bin/ara1400 demo > /dev/null
	./bin/ara1400 orbita exemplo/orbitas.json > /dev/null
clean:
	rm -f bin/.ara1400-bin
