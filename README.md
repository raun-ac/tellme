
# tellme

- a zero dependency, streaming `wc` written in pure Go's standard library

- uses 32kb buffer, ~7 mb peak RSS at any file size

- 2-6x faster than `wc -m`

- supports `-c`, `-m`, `-l` and `-w` flags

- currently supports file arguments only, stdin support is not implemented yet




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

Pass a .txt file as an argument
```bash
tellme timetable.txt
```
Output:

```text
45677 45600 timetable.txt
```

## Roadmap

- [x] Added (-c) flag to print the byte counts
- [x] Added (-m) flag to print the character counts
- [x] Added (-l) flag to print the newline counts
- [x] Added (-w) flag to print the word counts
- [ ] Add piped stdin support for (-m), (-l), (-w) flags
- [ ] Add (--help) to display a wc like man page in the terminal and exit
- [ ] Add (--version) to output version information and exit

## License

Licensed under the [MIT License](LICENSE).

