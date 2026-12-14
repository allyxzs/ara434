.PHONY: test demo grafico serve

test:
	go test ./...

demo:
	./bin/ara434 demo

grafico:
	./bin/ara434 grafico

serve:
	./bin/ara434 serve
