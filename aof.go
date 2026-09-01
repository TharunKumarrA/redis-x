package main

import (
	"bufio"
	"io"
	"os"
	"sync"
)

type Aof struct {
	file *os.File
	mu   sync.Mutex
}

func NewAof(path string) (*Aof, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	return &Aof{file: file}, nil
}

func (aof *Aof) Close() error {
	aof.mu.Lock()
	defer aof.mu.Unlock()
	return aof.file.Close()
}

func (aof *Aof) Write(value Value) error {
	aof.mu.Lock()
	defer aof.mu.Unlock()

	if _, err := aof.file.Write(value.Marshal()); err != nil {
		return err
	}
	return aof.file.Sync()
}

func (aof *Aof) Read(callback func(Value)) error {
	aof.mu.Lock()
	defer aof.mu.Unlock()

	if _, err := aof.file.Seek(0, io.SeekStart); err != nil {
		return err
	}

	resp := NewResp(bufio.NewReader(aof.file))
	for {
		value, err := resp.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		callback(value)
	}
}
