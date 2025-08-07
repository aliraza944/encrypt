package main

import (
	"os"
	"testing"
)

func TestValidation(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "testfile.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name()) // clean up after test

	tests := []struct {
		desc      string
		options   Options
		expectErr bool
	}{
		{"missing key", Options{path: tmpFile.Name(), key: "", mode: "e"}, true},
		{"missing path", Options{path: "", key: "12345678901234567890123456789012", mode: "e"}, true},
		{"invalid mode", Options{path: tmpFile.Name(), key: "12345678901234567890123456789012", mode: "x"}, true},
		{"file not found", Options{path: "nofile.txt", key: "12345678901234567890123456789012", mode: "e"}, true},
		{"valid input", Options{path: tmpFile.Name(), key: "12345678901234567890123456789012", mode: "e"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			err := tt.options.validation()
			if tt.expectErr && err == nil {
				t.Errorf("expected error but got nil")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("expected no error but got %v", err)
			}
		})
	}
}

func TestEncryption(t *testing.T) {

	tmpFile, err := os.CreateTemp("", "testfile.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	writeToFile(tmpFile.Name(), "hello world")

	defer os.Remove(tmpFile.Name())
	testCases := []struct {
		desc    string
		options Options
	}{
		{"File Encryption", Options{path: tmpFile.Name(), key: "12345678901234567890123456789012", mode: "e"}},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {

			encryptFile(tc.options.path, tc.options.key)

			content := readFromFile(tc.options.path)
			if string(content) == "hello world" {
				t.Errorf("file ecryption failed")
			}

		})
	}
}

func TestDecryption(t *testing.T) {

	tmpFile, err := os.CreateTemp("", "testfile.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	writeToFile(tmpFile.Name(), "hello world")

	defer os.Remove(tmpFile.Name())
	testCases := []struct {
		desc    string
		options Options
	}{
		{"File - Decryption", Options{path: tmpFile.Name(), key: "12345678901234567890123456789012", mode: "d"}},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {

			encryptFile(tc.options.path, tc.options.key)

			content := readFromFile(tc.options.path)
			if string(content) == "hello world" {
				t.Errorf("file ecryption failed")
			}

			decryptFile(tc.options.path, tc.options.key)

			c := readFromFile(tc.options.path)
			if string(c) != "hello world" {
				t.Errorf("unable to decrypt file")
			}
		})
	}
}
