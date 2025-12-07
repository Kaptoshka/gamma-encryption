package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"gamma-encryption/internal/cipher"
	"gamma-encryption/internal/fileio"
)

func main() {
	filepath := flag.String("file_path", "", "Path to the file to decrypt")
	flag.Parse()

	data, err := fileio.ReadDataFromFile(*filepath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	salt, encryptedData := parseData(data)

	fmt.Println("encrypted data len:", len(encryptedData))
	fmt.Println("salt len:", len(salt))

	decryptedData, err := cipher.Decrypt(encryptedData, salt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decrypting data: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Расшифрованный текст:%s\nСоль:%s", string(decryptedData), string(salt))
}

func parseData(data []byte) ([]byte, []byte) {
	var i int
	var saltLenStr string
	for i = range len(data) {
		if data[i] >= '0' && data[i] <= '9' {
			saltLenStr += string(data[i])
		} else {
			break
		}
	}

	saltLength, err := strconv.Atoi(saltLenStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing salt length: %v\n", err)
		os.Exit(1)
	}
	saltStart := i + 1
	saltEnd := saltStart + saltLength

	salt := data[saltStart:saltEnd]
	encryptedData := data[saltEnd:]
	return salt, encryptedData
}
