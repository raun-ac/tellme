
# tellme

- building my own unix `wc` tool from scratch in Go

- At this stage, it only prints bytes(-c) and characters(-m) of a txt file

- Performance and accuracy wise, it is at par (and sometimes exceed) with the wc tool

- Use it for a pure ascii, utf-8/multibyte, small(wc wins here), large or very large text files and see it yourself, i will be adding a   performance benchmark soon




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
- [ ] Add (-nc) flag to print the newline counts
- [ ] Add (-L) flag to print the maximum display width
- [ ] Add (-wc) flag to print the word counts
- [ ] Add (--help) to display a wc like man page in the terminal and exit
- [ ] Add (--version) to output version information and exit

## License

Licensed under the [MIT License](LICENSE).

