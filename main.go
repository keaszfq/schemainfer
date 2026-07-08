package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "schemainfer:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	input, out, err := parseArgs(args)
	if err != nil {
		return err
	}
	records, err := readRecords(input)
	if err != nil {
		return err
	}
	schema := inferRecords(records)
	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, byte(10))
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "wrote %s from %d records", out, len(records))
	fmt.Fprintln(stdout)
	return nil
}

func parseArgs(args []string) (string, string, error) {
	var input string
	out := "schema.json"
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--out":
			i++
			if i >= len(args) {
				return "", "", fmt.Errorf("--out needs a path")
			}
			out = args[i]
		case strings.HasPrefix(arg, "--out="):
			out = strings.TrimPrefix(arg, "--out=")
			if out == "" {
				return "", "", fmt.Errorf("--out needs a path")
			}
		case strings.HasPrefix(arg, "-"):
			return "", "", fmt.Errorf("unknown flag %s", arg)
		case input == "":
			input = arg
		default:
			return "", "", fmt.Errorf("too many input files")
		}
	}
	if input == "" {
		return "", "", fmt.Errorf("usage: schemainfer samples.jsonl --out schema.json")
	}
	return input, out, nil
}

func readRecords(path string) ([]any, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	records := make([]any, 0)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		value, err := decodeLine(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", len(records)+1, err)
		}
		records = append(records, value)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

func decodeLine(line string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(line))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("trailing data")
	}
	return value, nil
}
