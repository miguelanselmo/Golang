package main

import (
	. "examples/interfaces/2"
	"os"
)

// Define a small, focused interface
type Writer interface {
	Write(data []byte) (int, error)
}

// A struct that implements the Writer interface
type FileWriter struct {
	File *os.File
}

func (fw *FileWriter) Write(data []byte) (int, error) {
	return fw.File.Write(data)
}

type LogWriter struct {
	File *os.File
}

func (lw *LogWriter) Write(data []byte) (int, error) {
	return lw.File.Write(data)
}

// Function that works with any Writer
func WriteToFile(w Writer, message string) error {
	_, err := w.Write([]byte(message))
	return err
}

func main() {
	/*file, err := os.Create("log.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	writer := &FileWriter{File: file}
	WriteToFile(writer, "Hello1, interfaces!")

	writer2 := &LogWriter{File: file}
	WriteToFile(writer2, "Hello2, interfaces!")*/
	MainDraw()
}
