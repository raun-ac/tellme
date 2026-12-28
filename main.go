package main

import (
	"fmt"
	"os"
	"unicode/utf8"
	"flag"
	"bytes"
)


var byte_count int64 = 0
var char_count int64 = 0
var newline_count int64 = 0

// calculates bytes of the file
func calc_byte_cnt(filebc string) {

	info, err := os.Stat(filebc)
	if (err != nil) {
		fmt.Println("Something broke inside the calc_byte_cnt function of this program. Contact the developer")
	}

	byte_count = int64(info.Size())
}


// calculates character in the file
func calc_char_cnt(filecc string) {


	var char_cnt int64 = 0

	file, err := os.Open(filecc)
	if (err != nil) {
		fmt.Println("calc_char_cnt function failed while performing os.Open()")
	}


	defer file.Close()
	
	
	// finding the byte count of the file
	info, err := os.Stat(filecc)
	if (err != nil) {
		fmt.Println("calc_char_cnt failed while performing os.Stat()")
	}

	byte_count := info.Size()

	if (byte_count == 0) {
		return
	}


	// using 32 KB buffer
	loop_cnt := (byte_count / 32000)
	//last buffer size to read after the loop iteration ends
	last_buff := (byte_count % 32000)
	buffer_char_cnt := 0


	buffer := make([]byte, 32000)



	for i := 1; i <= int(loop_cnt); i++ {

		//buffer := make([]byte, 32000)

		n, err := file.Read(buffer)
		if (err != nil) {
			fmt.Println("calc_char_cnt failed while file.Read()")
		}

		buffer_char_cnt = utf8.RuneCount(buffer[:n])

		for k := 0; k <= 2; k++ {
			if ((utf8.RuneStart(buffer[k]))) {
				break
			} else {
				buffer_char_cnt--
			}
		}


		for j := 1; j <= 3 && j <= n; j++ {
			if ((utf8.RuneStart(buffer[n-j]))) {

				idx := n-j
				if (!(utf8.FullRune(buffer[idx:n]))) {
					buffer_char_cnt = buffer_char_cnt - (j-1)
				}

				break
			}
		}

		

		char_cnt += int64(buffer_char_cnt)
		buffer_char_cnt = 0
	}

	if (last_buff > 0) {

		buffer := make([]byte, last_buff)

		n, err := file.Read(buffer)
		if (err != nil) {
			fmt.Println("Last buffer not read properly")
		}

		char_cnt += int64(utf8.RuneCount(buffer[:n]))

		for x := 0; x <= 2 && x < n; x++ {
			
			if ((utf8.RuneStart(buffer[x]))) {
				break
			} else {
				char_cnt--
			}

		}
		
	}

	char_count = char_cnt
}

func calc_newline_cnt(filecc string) {

	var newline_cnt int64 = 0

	file, err := os.Open(filecc)
	if (err != nil) {
		fmt.Println("function failed while performing os.Open()")
	}


	defer file.Close()

	// finding the byte count of the file
	info, err := os.Stat(filecc)
	if (err != nil) {
		fmt.Println("function failed while performing os.Stat()")
	}

	byte_count := info.Size()

	if (byte_count == 0) {
		return
	}

	// using 32 KB buffer
	loop_cnt := (byte_count / 32000)
	//last buffer size to read after the loop iteration ends
	last_buff := (byte_count % 32000)


	buffer := make([]byte, 32000)
	newline := []byte{'\n'}
	var buffer_cnt int64 = 0

	for i := int64(1); i <= int64(loop_cnt); i++ {

		_, err := file.Read(buffer)
		if (err != nil) {
			fmt.Println("failed while performing file.Read(buffer)")
		}

		buffer_cnt = int64(bytes.Count(buffer, newline))
		newline_cnt += buffer_cnt
		buffer_cnt = 0
	}

	buffer_cnt = 0


	if (last_buff > 0) {

		buffer := make([]byte, last_buff)

		_, err := file.Read(buffer)
		if (err != nil) {
			fmt.Println("failed while reading the last buffer")
		}

		buffer_cnt = int64(bytes.Count(buffer, newline))
		newline_cnt += buffer_cnt


	}

	newline_count = newline_cnt
}


func main() {

	bytesFlag := flag.Bool("c", false, "Count bytes")
    charsFlag := flag.Bool("m", false, "Count characters")
	newlineFlag := flag.Bool("l", false, "Count newline")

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
	
	case *newlineFlag:
		calc_newline_cnt(filename)
		fmt.Println(newline_count,filename)

    default:
        calc_byte_cnt(filename)
		calc_char_cnt(filename)
		calc_newline_cnt(filename)
		fmt.Println(byte_count,char_count,newline_count,filename)
    }
}


