package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

type Options struct {
	path string
	key  string
	mode string
}

func (o *Options) validation() error {

	if o.key == "" {
		return errors.New("Encryption key is required.")
	}
	if o.path == "" {
		return errors.New("File path missing. Please specify the file location.")
	}

	if o.mode != "d" && o.mode != "e" {
		return errors.New("Mode (-m) must be 'e' (encrypt) or 'd' (decrypt).")
	}

	if _, err := os.Stat(o.path); err != nil {
		return errors.New("File not found.")
	}

	return nil

}

func checkError(e error) {
	if e != nil {
		fmt.Println(e)
		os.Exit(1)
	}
}

func main() {

	var opt Options
	flag.StringVar(&opt.mode, "m", "e", "mode for encryption of decryption")
	flag.StringVar(&opt.key, "k", "", "private key 32bit for encryption")
	flag.StringVar(&opt.path, "p", "", "file path")

	flag.Parse()

	err := opt.validation()
	checkError(err)

	if opt.mode == "d" {
		decryptFile(opt.path, opt.key)
		fmt.Println("Decryption successful – file unlocked.")
	} else {
		encryptFile(opt.path, opt.key)
		fmt.Println("Encryption finished – file secured")
	}

}

func encryptFile(path string, k string) {

	key := []byte(k)
	fContent := readFromFile(path)

	gcm, nonce := generateGCM(key)

	enc := encryptAES(fContent, nonce, gcm)

	writeToFile(path, enc)
}

func decryptFile(path string, k string) {

	key := []byte(k)
	fContent := readFromFile(path)
	gcm, _ := generateGCM(key)

	data := decryptAES(string(fContent), gcm)
	writeToFile(path, data)
}

func readFromFile(path string) []byte {

	content, err := os.ReadFile(path)
	checkError(err)
	return content
}

func writeToFile(path string, data string) {
	d1 := []byte(data)
	err := os.WriteFile(path, d1, 0644)
	checkError(err)
}

func generateGCM(key []byte) (cipher.AEAD, []byte) {

	block, err := aes.NewCipher(key)

	if err != nil {
		checkError(errors.New("invalid key"))
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		checkError(errors.New("invalid key"))
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		checkError(errors.New("invalid key"))
	}

	return gcm, nonce

}

func encryptAES(text []byte, nonce []byte, gcm cipher.AEAD) string {

	cipherText := gcm.Seal(nonce, nonce, text, nil)
	return hex.EncodeToString(cipherText)

}

func decryptAES(enc string, gcm cipher.AEAD) string {

	decodedCipher, err := hex.DecodeString(enc)
	if err != nil {
		checkError(errors.New("error decrypting file"))
	}

	decData, err := gcm.Open(nil, decodedCipher[:gcm.NonceSize()], decodedCipher[gcm.NonceSize():], nil)
	if err != nil {
		checkError(errors.New("error decrypting file"))
	}

	return string(decData)

}
