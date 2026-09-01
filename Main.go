package main

import (
	"fmt"
	"io"
	"net"
	"strings"
)

type Writer struct {
	writer io.Writer
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{writer: writer}
}

func (w *Writer) Write(value Value) error {
	_, err := w.writer.Write(value.Marshal())
	return err
}

func main() {
	fmt.Println("Listening on port :6379")

	// Create a new server
	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer l.Close()

	aof, err := NewAof("database.aof")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer aof.Close()

	if err := aof.Read(func(value Value) {
		if value.typ != "array" || len(value.array) == 0 || value.array[0].typ != "bulk" {
			return
		}
		command := strings.ToUpper(value.array[0].bulk)
		if handler, ok := Handlers[command]; ok {
			handler(value.array[1:])
		}
	}); err != nil {
		fmt.Println("error reading AOF:", err)
		return
	}

	// Listen for connections
	conn, err := l.Accept()
	if err != nil {
		fmt.Println(err)
		return
	}

	defer conn.Close()
	resp := NewResp(conn)
	writer := NewWriter(conn)

	for {
		value, err := resp.Read()
		if err != nil {
			fmt.Println(err)
			return
		}

		if value.typ != "array" || len(value.array) == 0 || value.array[0].typ != "bulk" {
			if err := writer.Write(Value{typ: "error", str: "ERR expected command array"}); err != nil {
				fmt.Println("error writing to client:", err)
				return
			}
			continue
		}

		command := strings.ToUpper(value.array[0].bulk)
		args := value.array[1:]
		handler, ok := Handlers[command]
		if !ok {
			if err := writer.Write(Value{typ: "error", str: "ERR unknown command '" + command + "'"}); err != nil {
				fmt.Println("error writing to client:", err)
				return
			}
			continue
		}

		if command == "SET" || command == "HSET" {
			if err := aof.Write(value); err != nil {
				fmt.Println("error writing AOF:", err)
				return
			}
		}

		if err := writer.Write(handler(args)); err != nil {
			fmt.Println("error writing to client:", err)
			return
		}
	}
}
