package ui

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// InputReader provides structured user input methods from an io.Reader.
type InputReader struct {
	scanner *bufio.Scanner
	out     io.Writer
}

// NewInputReader creates a new input helper.
func NewInputReader(r io.Reader, w io.Writer) *InputReader {
	return &InputReader{
		scanner: bufio.NewScanner(r),
		out:     w,
	}
}

// ReadString asks the user for a required or default string.
func (ir *InputReader) ReadString(prompt, defaultValue string) string {
	for {
		if defaultValue != "" {
			fmt.Fprintf(ir.out, "%s [%s]: ", prompt, defaultValue)
		} else {
			fmt.Fprintf(ir.out, "%s: ", prompt)
		}

		if !ir.scanner.Scan() {
			return defaultValue
		}

		val := strings.TrimSpace(ir.scanner.Text())
		if val == "" {
			if defaultValue != "" {
				return defaultValue
			}
			fmt.Fprintln(ir.out, "\033[31mПоле не может быть пустым. Повторите ввод.\033[0m")
			continue
		}
		return val
	}
}

// ReadOptionalString asks the user for an optional string. An empty input returns nil.
func (ir *InputReader) ReadOptionalString(prompt string) *string {
	fmt.Fprintf(ir.out, "%s (нажмите Enter, чтобы оставить без изменений): ", prompt)
	if !ir.scanner.Scan() {
		return nil
	}
	val := strings.TrimSpace(ir.scanner.Text())
	if val == "" {
		return nil
	}
	return &val
}

// ReadInt asks for an integer within an optional range [min, max].
func (ir *InputReader) ReadInt(prompt string, minVal, maxVal int, defaultValue int) int {
	for {
		if defaultValue > 0 {
			fmt.Fprintf(ir.out, "%s [%d]: ", prompt, defaultValue)
		} else {
			fmt.Fprintf(ir.out, "%s: ", prompt)
		}

		if !ir.scanner.Scan() {
			return defaultValue
		}

		val := strings.TrimSpace(ir.scanner.Text())
		if val == "" && defaultValue > 0 {
			return defaultValue
		}

		n, err := strconv.Atoi(val)
		if err != nil {
			fmt.Fprintln(ir.out, "\033[31mВведите корректное целое число.\033[0m")
			continue
		}

		if (minVal != 0 || maxVal != 0) && (n < minVal || n > maxVal) {
			fmt.Fprintf(ir.out, "\033[31mЧисло должно быть в диапазоне от %d до %d.\033[0m\n", minVal, maxVal)
			continue
		}

		return n
	}
}

// ReadOptionalInt asks for an optional integer. Empty input returns nil.
func (ir *InputReader) ReadOptionalInt(prompt string, minVal, maxVal int) *int {
	for {
		fmt.Fprintf(ir.out, "%s (нажмите Enter, чтобы оставить без изменений): ", prompt)
		if !ir.scanner.Scan() {
			return nil
		}

		val := strings.TrimSpace(ir.scanner.Text())
		if val == "" {
			return nil
		}

		n, err := strconv.Atoi(val)
		if err != nil {
			fmt.Fprintln(ir.out, "\033[31mВведите корректное целое число или нажмите Enter.\033[0m")
			continue
		}

		if (minVal != 0 || maxVal != 0) && (n < minVal || n > maxVal) {
			fmt.Fprintf(ir.out, "\033[31mЧисло должно быть в диапазоне от %d до %d.\033[0m\n", minVal, maxVal)
			continue
		}

		return &n
	}
}

// Confirm asks a yes/no question.
func (ir *InputReader) Confirm(prompt string) bool {
	fmt.Fprintf(ir.out, "%s [y/N]: ", prompt)
	if !ir.scanner.Scan() {
		return false
	}
	val := strings.ToLower(strings.TrimSpace(ir.scanner.Text()))
	return val == "y" || val == "yes" || val == "д" || val == "да"
}
