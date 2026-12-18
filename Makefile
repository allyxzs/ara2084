.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2084-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2084 demo
grafico:
	./bin/ara2084 grafico assets/grafico.svg
serve:
	./bin/ara2084 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2084 grafico /tmp/ara2084-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2084-grafico-check.svg
	./bin/ara2084 demo > /dev/null
	./bin/ara2084 scenario exemplo/scenarios.json > /dev/null
clean:
	rm -f bin/.ara2084-bin
