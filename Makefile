.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara222-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara222 demo

grafico:
	./bin/ara222 grafico assets/grafico.svg

serve:
	./bin/ara222 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara222 grafico /tmp/ara222-grafico-check.svg
	diff assets/grafico.svg /tmp/ara222-grafico-check.svg
	./bin/ara222 demo > /dev/null
	./bin/ara222 analisar exemplo/amizades-exemplo.json > /dev/null
	./bin/ara222 --version

clean:
	rm -f bin/.ara222-bin
