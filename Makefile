.PHONY: test lint demo

RUN = go run ./plugin/scripts

test:
	test -z "$$(gofmt -l plugin/scripts/*.go tests/*.go examples)"
	go vet ./...
	cd examples/shop && go vet ./...
	cd examples/clean && go vet ./...
	go test ./...

lint:
	claude plugin validate ./plugin --strict
	claude plugin validate . --strict

# The shop example has findings on purpose, so -fail exits 1 there, and the
# broken module exits 2 (go run reports every non-zero exit as 1).
demo:
	$(RUN) -C examples/shop
	$(RUN) -fail -C examples/clean
	$(RUN) -C tests/testdata/zapsvc
	$(RUN) -fail -C examples/shop > /dev/null || test $$? -eq 1
	! $(RUN) -C tests/testdata/broken
