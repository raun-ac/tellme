
# tellme

• building my own unix `wc` tool from scratch in Go

• currently, it just tells the size of the file (in bytes), but soon it will mimic the exact core behaviour of the `wc` tool




## Installation

make sure Go is installed on your machine

1. if `$(go env GOPATH)/bin` is already in your `PATH`:

```bash
go install github.com/raun-ac/tellme@latest
```

2. if you want to build it from source and then later put it in your `PATH`:

```bash
git clone <https://github.com/raun-ac/tellme.git>
cd tellme
go build -o tellme .
```

3. if you just want to download, compile, save the executable binary in one of your `PATH` folders and start using it:
```bash
GOBIN="$HOME/.local/bin" go install github.com/raun-ac/tellme@latest
```

## Usage/Examples

Pass a .txt (or any) file as an argument
```bash
tellme timetable.jpeg
```
Output:

```text
Size (in bytes) :  92954
```

## Roadmap

will update soon

## License

Licensed under the [MIT License](LICENSE).

