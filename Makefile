.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara796-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara796 demo

grafico:
	./bin/ara796 grafico assets/grafico.svg

serve:
	./bin/ara796 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara796 grafico /tmp/ara796-grafico-check.svg
	diff assets/grafico.svg /tmp/ara796-grafico-check.svg
	./bin/ara796 demo > /dev/null
	./bin/ara796 buscar exemplo/repo.json "validar token" > /dev/null

clean:
	rm -f bin/.ara796-bin
