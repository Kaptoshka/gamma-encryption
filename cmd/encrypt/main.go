package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gamma-encryption/internal/cipher"
	"gamma-encryption/internal/fileio"
)

// = Задание 4 (+6 баллов). Разработать программу шифрования гаммированием.
// Задание состоит в написании программы для шифрования текста гаммированием.
// Текст для шифрования должен располагаться в файле.
// Программа должна на основе дополнительной информации
// (соли, вводимой в диалоговом режиме) генерирровать последовательность псевдослучайных байт,
// которые накладываются на файл. Соль сохраняется вместе с зашифрованным файлом.
//
// Программа дешифрования выводит полученный текст и соль.
//
// Программа реализуется в виде 2-х независимых модулей.
// Шифруемая информация должна помещаться в новый файл
// и на этом первый модуль должен останавливать свою работу.
//
// Программа дешифрования должна инициализироваться независимо от программы шифрования.

func main() {
	filePath := flag.String("file_path", "./encrypt-me.txt", "Path to the file to encrypt")
	salt := flag.String("salt", "", "Salt for encryption")
	flag.Parse()

	data, err := fileio.ReadDataFromFile(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read file: %v", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stdout, "data contain %s", string(data))

	saltBytes := []byte(*salt)

	encrypted, err := cipher.Encrypt(data, saltBytes)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to encrypt data: %v", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stdout, "encrypted: %s", string(encrypted))

	saltLen := []byte(strconv.Itoa(len(*salt)))
	colon := []byte(":")

	fmt.Println("salt len:", len(saltBytes))
	fmt.Println("encrypted len:", len(encrypted))

	dataToFile := make([]byte, 0, len(saltLen)+len(colon)+len(saltBytes)+len(encrypted))

	dataToFile = append(dataToFile, saltLen...)
	dataToFile = append(dataToFile, colon...)
	dataToFile = append(dataToFile, saltBytes...)
	dataToFile = append(dataToFile, encrypted...)

	dir := filepath.Dir(*filePath)
	originalFileName := filepath.Base(*filePath)
	ext := filepath.Ext(originalFileName)
	baseName := strings.TrimSuffix(originalFileName, ext)

	newBaseName := baseName + "_enc"

	outputFilePath := filepath.Join(dir, newBaseName+ext)

	err = fileio.WriteDataToFile(outputFilePath, dataToFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to write encrypted data to file: %v", err)
		os.Exit(1)
	}
}
