package mcts

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"

	"git.xiloe.fr/PLCS/rrserver/internal/utils"
)

type Function struct {
	Header uint32
	Hash   uint32
	Name   string
}

var Functions = map[uint32]string{}

func LoadFunctionsFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	Functions = map[uint32]string{}
	reader := io.Reader(file)
	for {
		var functionHeader uint32
		var functionName strings.Builder

		// Read function header
		if err := binary.Read(reader, binary.BigEndian, &functionHeader); err != nil {
			if err == io.EOF {
				break // End of file reached, stop reading
			}
			return fmt.Errorf("failed to read function header: %w", err)
		}

		// Read function name
		var char [1]byte
		for {
			if _, err := reader.Read(char[:]); err != nil {
				if err == io.EOF {
					break // End of file reached, stop reading
				}
				return fmt.Errorf("failed to read function name: %w", err)
			}
			if char[0] == 0 {
				break // Null terminator
			}
			functionName.WriteByte(char[0])
		}

		function := Function{
			Header: functionHeader,
			Hash:   utils.FNV1_32(functionName.String()),
			Name:   functionName.String(),
		}

		Functions[function.Hash] = function.Name
	}

	return nil
}
