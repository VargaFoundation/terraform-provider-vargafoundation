default: build

build:
	go build -o terraform-provider-vargafoundation

install: build
	mkdir -p ~/.terraform.d/plugins/registry.terraform.io/vargafoundation/vargafoundation/0.1.0/linux_amd64
	cp terraform-provider-vargafoundation ~/.terraform.d/plugins/registry.terraform.io/vargafoundation/vargafoundation/0.1.0/linux_amd64/

test:
	go test ./... -v -count=1

testacc:
	TF_ACC=1 go test ./... -v -count=1 -timeout 120m

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .

generate:
	go generate ./...

clean:
	rm -f terraform-provider-vargafoundation

.PHONY: default build install test testacc lint fmt generate clean
