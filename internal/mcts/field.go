package mcts

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type FieldType uint16

const (
	_ FieldType = iota + 1
	Byte
	Unsigned
	Short
	Int
	Float
	Double
	Long
	Id
	DateTime
	_ // unknown
	String
	DataSet
	Guid
	Blob
	AccountId   = 0x0209
	CharacterId = 0x0309
	ClanId      = 0x0409
	InstanceId  = 0x0709
	MatchId     = 0x0809
	PlayerId    = 0x0909
	QueueId     = 0x0A09
	ServerId    = 0x0B09
	TeamId      = 0x0C09
	Custom      = 0xFFFE
	Grouped     = 0xFFFF
)

var fieldTypeToString = map[FieldType]string{
	Byte:        "Byte",
	Unsigned:    "Unsigned",
	Short:       "Short",
	Int:         "Int",
	Float:       "Float",
	Double:      "Double",
	Long:        "Long",
	Id:          "Id",
	DateTime:    "DateTime",
	String:      "String",
	DataSet:     "DataSet",
	Guid:        "Guid",
	Blob:        "Blob",
	AccountId:   "AccountId",
	CharacterId: "CharacterId",
	ClanId:      "ClanId",
	InstanceId:  "InstanceId",
	MatchId:     "MatchId",
	PlayerId:    "PlayerId",
	QueueId:     "QueueId",
	ServerId:    "ServerId",
	TeamId:      "TeamId",
	Custom:      "Custom",
	Grouped:     "Grouped",
}

type Field struct {
	Header uint16
	Type   FieldType
	Name   string
	Index  uint16
}

var (
	Fields     map[string]Field // Maps names to fields
	FieldIndex []Field          // Slice for index-based access
)

var customFields = []Field{
	{Type: Custom, Name: "KEY", Index: 3731},
	{Type: Custom, Name: "IV", Index: 3732},
}

func (t FieldType) String() string {
	if str, ok := fieldTypeToString[t]; ok {
		return str
	}
	return "Unknown"
}

func (f *Field) MarshalJSON() ([]byte, error) {
	return json.Marshal(&struct {
		Header uint16 `json:"-"`
		Type   string `json:"type,omitempty"`
		Name   string `json:"name,omitempty"`
		Index  uint16 `json:"-"`
	}{
		Header: f.Header,
		Type:   f.Type.String(),
		Name:   f.Name,
		Index:  f.Index,
	})
}

func LoadFieldsFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	Fields = map[string]Field{}
	FieldIndex = []Field{}
	reader := io.Reader(file)

	index := uint16(0)
	for {
		var fieldHeader, fieldType uint16
		var fieldName strings.Builder

		// Read field header
		if err := binary.Read(reader, binary.BigEndian, &fieldHeader); err != nil {
			if err == io.EOF {
				break // End of file reached, stop reading
			}
			return fmt.Errorf("failed to read field header: %w", err)
		}

		// Read field type
		if err := binary.Read(reader, binary.BigEndian, &fieldType); err != nil {
			if err == io.EOF {
				break // End of file reached, stop reading
			}
			return fmt.Errorf("failed to read field type: %w", err)
		}

		// Read field name
		var char [1]byte
		for {
			if _, err := reader.Read(char[:]); err != nil {
				if err == io.EOF {
					break // End of file reached, stop reading
				}
				return fmt.Errorf("failed to read field name: %w", err)
			}
			if char[0] == 0 {
				break // Null terminator
			}
			fieldName.WriteByte(char[0])
		}

		field := Field{
			Header: fieldHeader,
			Type:   FieldType(fieldType),
			Name:   fieldName.String(),
			Index:  index,
		}

		Fields[field.Name] = field
		FieldIndex = append(FieldIndex, field)
		index++
	}

	for _, field := range customFields {
		Fields[field.Name] = field
		FieldIndex = append(FieldIndex, field)
	}

	return nil
}
