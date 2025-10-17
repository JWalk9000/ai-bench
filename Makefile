build:
	bash scripts/build-static.sh

install:
	bash install/install.sh

uninstall:
	bash install/uninstall.sh

clean:
	rm -rf dist/

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

.PHONY: build install uninstall clean test fmt vet