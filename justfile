set dotenv-load
set dotenv-override

build_dir := "bin"
build_bin := f"{{build_dir}}/golinks"
go_main := "./cmd/golinks/main.go"

export CGO_ENABLED := "1"
export GOARCH := `uname -m | sed -E 's/^x86_64$/amd64/g'`
export GOOS := "linux"

_default:
    @just -f {{justfile()}} --list

_deps:
    go mod tidy
    go mod download

# build application
build: _deps
    go build -v -o {{build_bin}} {{go_main}} 

# run application
run: _deps
    go run {{go_main}}

# run application with data race detection enabled 
race: _deps
    go run -race {{go_main}} 

# Remove build directory
clean:
    rm -rf {{build_dir}}
