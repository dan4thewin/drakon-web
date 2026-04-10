GOFLAGS=-gcflags='all=-l'
BIN=drakon-web

all:V: build

build:V:
	GOFLAGS=$GOFLAGS go build -o $BIN .

test:V:
	GOFLAGS=$GOFLAGS go test ./... -count=1

vet:V:
	go vet ./...

fmt:V:
	test -z "$(gofmt -l .)"

lint:V: vet fmt

coverage:V:
	GOFLAGS=$GOFLAGS go test ./... -coverprofile=/tmp/cover.out -count=1
	go tool cover -func=/tmp/cover.out

coverage-html:V: coverage
	go tool cover -html=/tmp/cover.out

complexity:V:
	gocyclo -top 20 .

check:V: lint test complexity
	echo "=== errcheck ==="
	errcheck -exclude errcheck-exclude -ignoretests ./...
	echo "=== staticcheck ==="
	staticcheck ./...
	echo "all checks passed"

setup:V:
	test -d static && echo "static/ already exists" && exit 0; \
	git clone --depth 1 https://github.com/stepan-mitkin/drakonhub_desktop /tmp/drakonhub_desktop && \
	cp -r /tmp/drakonhub_desktop/src/static . && \
	rm -rf /tmp/drakonhub_desktop && \
	echo "static assets installed"

clean:V:
	rm -f $BIN

install-hooks:V:
	cp pre-commit.sh .git/hooks/pre-commit
	chmod +x .git/hooks/pre-commit
	echo "pre-commit hook installed"
