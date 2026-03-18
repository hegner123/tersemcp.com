default:
    @just --list

build:
    templ generate
    go build -o tersemcp .
    codesign -s - tersemcp

test:
    go test ./...

install: build
    cp tersemcp /usr/local/bin/

clean:
    rm -f tersemcp

run: build
    ./tersemcp
