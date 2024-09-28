package mcts

import (
	"bytes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net"
	"sort"

	"git.xiloe.fr/PLCS/rrserver/internal/utils"
)

type Packet struct {
	Size         uint16            `json:"size"`
	Encrypted    uint16            `json:"encrypted"`
	FunctionHash uint32            `json:"-"`
	FunctionName string            `json:"function_name"`
	EntryCount   uint16            `json:"entry_count"`
	Data         []byte            `json:"-"`
	Entries      map[string]*Entry `json:"entries,omitempty"`
}

func (p *Packet) Encrypt(s cipher.Stream) {
	const chunkSize = 0x7FE
	dataSize := len(p.Data)
	for offset := 0; offset < dataSize; offset += chunkSize {
		end := offset + chunkSize
		if end > dataSize {
			end = dataSize
		}
		// Encrypt by chunks of 0x7FE bytes (big packets :LMAO:)
		s.XORKeyStream(p.Data[offset:end], p.Data[offset:end])
	}
}

func (p *Packet) Decrypt(s cipher.Stream) {
	const chunkSize = 0x7FE
	dataSize := len(p.Data)
	for offset := 0; offset < dataSize; offset += chunkSize {
		end := offset + chunkSize
		if end > dataSize {
			end = dataSize
		}
		// Decrypt by chunks of 0x7FE bytes (big packets :LMAO:)
		s.XORKeyStream(p.Data[offset:end], p.Data[offset:end])
	}
}

func (p *Packet) Send(conn net.Conn, s cipher.Stream) error {
	if p.Encrypted == 0x0001 {
		p.Encrypt(s)
	}

	if p.Size >= 0x7FE {
		totalBytesSent := 0
		buf := bytes.NewBuffer(make([]byte, 0, 0x5B4))
		for p.Size > 0 {
			buf.Reset()

			for buf.Available() > 0 && p.Size > 0 {
				var chunkSize int
				if totalBytesSent%0x7FE == 0 {
					packetHeader := []byte{0x00, 0x00, 0x00, byte(p.Encrypted)}

					if p.Size >= 0x7FE {
						chunkSize = buf.Available()
					} else {
						chunkSize = min(int(p.Size), buf.Available())
						packetSize := make([]byte, 2)
						binary.LittleEndian.PutUint16(packetSize, uint16(p.Size))
						packetHeader = []byte{packetSize[0], packetSize[1], 0x00, byte(p.Encrypted)}
					}

					buf.Write(packetHeader)

				} else {
					remainder := totalBytesSent % 0x7FE
					chunkSize = 0x7FE - remainder
					chunkSize = min(int(chunkSize), int(buf.Available()))
					if p.Size < 0x7FE {
						chunkSize = min(int(p.Size), chunkSize)
					}
				}

				buf.Write(p.Data[:chunkSize])
				p.Data = p.Data[chunkSize:]
				p.Size -= uint16(chunkSize)

				if totalBytesSent%0x7FE == 0 {
					chunkSize += 4
					totalBytesSent += chunkSize - 4
				} else {
					totalBytesSent += chunkSize
				}
			}

			if _, err := conn.Write(buf.Bytes()); err != nil {
				return fmt.Errorf("failed to send packet: %w", err)
			}
			//fmt.Println("Sent packet:", len(buf.Bytes()))
		}

		return nil
	}

	// Smaller packets handling
	packetSize := make([]byte, 2)
	binary.LittleEndian.PutUint16(packetSize, uint16(p.Size))
	packetHeader := []byte{packetSize[0], packetSize[1], 0x00, byte(p.Encrypted)}
	p.Data = append(packetHeader, p.Data...)

	if _, err := conn.Write(p.Data); err != nil {
		return fmt.Errorf("failed to send packet: %w", err)
	}
	//fmt.Println("Sent packet:", len(p.Data))

	return nil
}

func (p *Packet) Unmarshal() error {
	if len(p.Data) < 5 {
		log.Printf("packet data is too short: %d, data: 0x%X", len(p.Data), p.Data)
		return errors.New("packet data is too short")
	}

	reader := bytes.NewReader(p.Data)
	zeroByte := make([]byte, 1)
	if err := binary.Read(reader, binary.LittleEndian, &zeroByte); err == nil {
		if zeroByte[0] != 0x00 {
			return fmt.Errorf("zero byte is not 0x00: 0x%X", zeroByte[0])
		}
	}

	// Get the function hash
	if err := binary.Read(reader, binary.LittleEndian, &p.FunctionHash); err != nil {
		return fmt.Errorf("failed to read function hash: %w", err)
	}
	p.FunctionName = Functions[p.FunctionHash]
	if p.FunctionName == "" {
		log.Printf("unknown function hash: 0x%X ", p.FunctionHash)
	}

	// Get the field count
	if err := binary.Read(reader, binary.LittleEndian, &p.EntryCount); err != nil {
		return fmt.Errorf("failed to read field count: %w", err)
	}

	i := 0
	p.Entries = map[string]*Entry{}
	for i < int(p.EntryCount) {
		entries, err := UnmarshalEntry(reader)
		if err != nil {
			return err
		}

		for key, entry := range entries {
			p.Entries[key] = entry
		}
		i += len(entries)
	}

	return nil
}

func (p *Packet) Marshal() ([]byte, error) {
	if p.FunctionName == "" && p.FunctionHash == 0 {
		return nil, errors.New("function name/hash is empty")
	}

	buf := new(bytes.Buffer)
	buf.WriteByte(0x00) // Add the first byte

	// Write the function hash
	if p.FunctionHash == 0 {
		p.FunctionHash = utils.FNV1_32(p.FunctionName)
	}
	if err := binary.Write(buf, binary.LittleEndian, p.FunctionHash); err != nil {
		return nil, fmt.Errorf("failed to write function hash: %w", err)
	}

	// Write the entry count
	p.EntryCount = uint16(len(p.Entries))
	if err := binary.Write(buf, binary.LittleEndian, p.EntryCount); err != nil {
		return nil, fmt.Errorf("failed to write entry count: %w", err)
	}

	// calculate the bytesize of each entry
	calcEntriesByteSize(p.Entries)

	var keys []string
	for k := range p.Entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Write the entries
	for _, k := range keys {
		entry := p.Entries[k]
		if !isGroupable(entry.Type) {
			if err := entry.Marshal(k, buf); err != nil {
				return nil, err
			}
		}
	}

	// Write the groups
	groups := GroupByByteSize(p.Entries)
	for _, group := range groups {
		if err := group.Marshal(buf); err != nil {
			return nil, err
		}
	}

	p.Size = uint16(len(buf.Bytes()))
	return buf.Bytes(), nil
}

func calcEntriesByteSize(entries map[string]*Entry) {
	for _, entry := range entries {
		switch entry.Value.(type) {
		case []byte:
			entry.ByteSize = len(entry.Value.([]byte))
		default:
			if isGroupable(entry.Type) {
				if entry.Value != nil {
					entry.ByteSize = calculateByteSize(entry.Value)
				}
			} else if entry.Type == DataSet {
				for _, row := range entry.DataSet.Rows {
					calcEntriesByteSize(row.Entries)
				}
			}
		}
	}
}
