package main

import (
	"fmt"
	"os"
	"unicode/utf8"
	"flag"
)


var byte_count int64 = 0
var char_count int64 = 0

// function which calculates bytes of the file
func calc_byte_cnt(filebc string) {

	info, err := os.Stat(filebc)
	if (err != nil) {
		fmt.Println("Something broke inside the calc_byte_cnt function of this program. Contact the developer")
	}

	byte_count = int64(info.Size())
}


//function which calculates character in the file
func calc_char_cnt(filecc string) {

	var char_cnt int64 = 0

	//  file handling
	file, err := os.Open(filecc)
	if (err != nil) {
		fmt.Println("Something is broken. Try running this program again.")
	}

	defer file.Close()

	// finding the byte count of the file
	info, err := os.Stat(filecc)
	if (err != nil) {
		fmt.Println("Something broke inside the calc_char_cnt function of this program. Contact the developer.")
	}

	byte_count := info.Size()


	// processing 32 KB at a time of a file
	loop_cnt := (byte_count / 32000)
	//last buffer size to read after the loop iteration ends
	last_buff := (byte_count % 32000)
	buffer_char_cnt := 0

	for i := 1; i <= int(loop_cnt); i++ {

		buffer := make([]byte, 32000)

		n, err := file.Read(buffer)
		if (err != nil) {
			fmt.Println("Something is broken. Try running this program again.")
		}

		buffer_char_cnt = utf8.RuneCountInString(string(buffer[:n]))
		char_cnt += int64(buffer_char_cnt)
		buffer_char_cnt = 0
	}

	buffer := make([]byte, last_buff)

	n, err := file.Read(buffer)

	char_cnt += int64(utf8.RuneCountInString(string(buffer[:n])))

	char_count = char_cnt

}


func main() {

	bytesFlag := flag.Bool("c", false, "Count bytes")
    charsFlag := flag.Bool("m", false, "Count characters")

	flag.Parse()

	args := flag.Args()

	if len(args) == 0 {
        fmt.Println("Usage: tellme filename")
        return
    }

	filename := args[0]

	switch {
    case *bytesFlag:
        calc_byte_cnt(filename)
		fmt.Println(byte_count,filename)

    case *charsFlag:
        calc_char_cnt(filename)
		fmt.Println(char_count,filename)

    default:
        calc_byte_cnt(filename)
		calc_char_cnt(filename)
		fmt.Println(byte_count,char_count,filename)
    }
}


