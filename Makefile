.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara585-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara585 demo

grafico:
	./bin/ara585 grafico assets/grafico.svg

serve:
	./bin/ara585 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara585 grafico /tmp/ara585-grafico-check.svg
	diff assets/grafico.svg /tmp/ara585-grafico-check.svg
	./bin/ara585 demo > /dev/null

clean:
	rm -f bin/.ara585-bin
