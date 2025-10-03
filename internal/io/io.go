package io

import (
	"bufio"
	"fmt"
	"os"
)

func ProcessStdin(processFn func(line string) error) error {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if err := processFn(line); err != nil {
			return fmt.Errorf("error processing line: %w", err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading stdin: %w", err)
	}

	return nil
}
