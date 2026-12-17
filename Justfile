set default-list := true
set minimum-version := "1.55.0"

commit := `git rev-parse HEAD`


##############################################################################
# Development.
##############################################################################

[group("build")]
[doc("build the binary")]
build:
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w \
		-X go.jamescun.com/main.commit={{ commit }} \
	" -o dist/balls main.go


[group("build")]
[doc("run the development build")]
run:
	go run main.go config.json


##############################################################################
# Deployment.
##############################################################################

[group("deploy")]
[doc("apply migrations to a database")]
migrate hostname:
	migrate -path db/migrations -database postgres://{{ hostname }}/balls?sslmode=disable up


##############################################################################
# Testing.
##############################################################################

[group("test")]
[doc("run full golanci-lint test suite")]
lint:
	golangci-lint run


[group("test")]
[doc("run all non-integration tests")]
test:
	go test -v -trimpath ./...


[group("test")]
[doc("run all tests")]
test-all:
	go test -v -trimpath -tags integration ./...
