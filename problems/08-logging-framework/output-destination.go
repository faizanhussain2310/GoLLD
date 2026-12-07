package main

import (
	"fmt"
	"os"
	"sync"
)

type OutputDestination interface {
	Log(*Log) error
}

type ConsoleOutput struct{}

func NewConsoleOutput() *ConsoleOutput {
	return &ConsoleOutput{}
}

func (c *ConsoleOutput) Log(l *Log) error {
	fmt.Println(l.String())
	return nil
}

type FileOutput struct {
	FilePath string
	File     *os.File
	mu       sync.Mutex // protects concurrent writes
}

func NewFileOutput(filePath string) (*FileOutput, error) {
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, err
	}
	return &FileOutput{FilePath: filePath, File: file}, nil
}

func (fo *FileOutput) Log(l *Log) error {
	fo.mu.Lock()
	defer fo.mu.Unlock()
	_, err := fo.File.WriteString(l.String() + "\n")
	return err
}

// can implement DB handling
type DatabaseOutput struct {
}

func NewDatabaseOutput() *DatabaseOutput {
	return &DatabaseOutput{}
}

func (db *DatabaseOutput) Log(l *Log) error {
	return nil
}
