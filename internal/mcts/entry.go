package mcts

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"sort"
	"unicode/utf8"

	"git.xiloe.fr/PLCS/rrserver/internal/utils"
)

type Row struct {
	EntryCount uint16            `json:"-"`
	Entries    map[string]*Entry `json:"entries,omitempty"`
}

type RowSet struct {
	RowCount uint32 `json:"-"`
	Rows     []Row  `json:"rows,omitempty"`
}

type Entry struct {
	Type     FieldType   `json:"type"`
	ByteSize int         `json:"-"`
	Value    interface{} `json:"value,omitempty"`
	DataSet  RowSet      `json:"dataset,omitempty"`
	UTF32    bool        `json:"is_utf32,omitempty"`
}

type IndexedEntry struct {
	Key   string
	Entry *Entry
}

type EntryGroup struct {
	ByteSize int
	Entries  map[string]Entry
}

func (e *Entry) MarshalJSON() ([]byte, error) {
	type Alias Entry
	switch e.Type {
	case String:
		str, _ := e.ReadString()
		return json.Marshal(&struct {
			*Alias
			Type  string `json:"type,omitempty"`
			Value any    `json:"value,omitempty"`
		}{
			Alias: (*Alias)(e),
			Type:  e.Type.String(),
			Value: str,
		})
	case Guid:
		guid, _ := e.ReadGuid()
		return json.Marshal(&struct {
			*Alias
			Type  string `json:"type,omitempty"`
			Value any    `json:"value,omitempty"`
		}{
			Alias: (*Alias)(e),
			Type:  e.Type.String(),
			Value: guid,
		})
	case DateTime:
		datetime, _ := e.ReadDatetime()
		return json.Marshal(&struct {
			*Alias
			Type  string `json:"type,omitempty"`
			Value any    `json:"value,omitempty"`
		}{
			Alias: (*Alias)(e),
			Type:  e.Type.String(),
			Value: datetime,
		})
	default:
		return json.Marshal(&struct {
			*Alias
			Type string `json:"type,omitempty"`
		}{
			Alias: (*Alias)(e),
			Type:  e.Type.String(),
		})
	}
}

func (e *Entry) ReadString() (string, error) {
	if e.Type != String {
		return "", errors.New("entry is not a string")
	}
	if e.UTF32 {
		str, _ := utils.UTF32toUTF8(e.Value.([]byte))
		return str, nil
	}
	str, _ := utils.UTF16toUTF8(e.Value.([]byte))
	return str, nil
}

func (e *Entry) ReadDatetime() (string, error) {
	if e.Type != DateTime {
		return "", errors.New("entry is not a datetime")
	}
	data, ok := e.Value.(uint64)
	if !ok {
		return "", fmt.Errorf("invalid data type: expected uint64, got %T", e.Value)
	}

	low := uint32(data & 0xFFFFFFFF)
	high := uint32(data >> 32)
	return utils.FiletimeToTime(low, high).String(), nil
}

func (e *Entry) ReadGuid() (string, error) {
	if e.Type != Guid {
		return "", errors.New("entry is not a guid")
	}
	dataBytes, ok := e.Value.([]byte)
	if !ok {
		return "", fmt.Errorf("invalid data type: expected []byte, got %T", e.Value)
	}
	return fmt.Sprintf("%08X-%04X-%04X-%04X-%012X", dataBytes[0:4], dataBytes[4:6], dataBytes[6:8], dataBytes[8:10], dataBytes[10:]), nil
}

func (e *Entry) Marshal(key string, buf *bytes.Buffer) error {
	switch e.Type {
	case Guid:
		if err := writeFieldHeader(7, 1, buf); err != nil {
			return err
		}
		if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
			return fmt.Errorf("failed to write guid field index: %w", err)
		}
	case Blob:
		if err := writeFieldHeader(8, 1, buf); err != nil {
			return err
		}
		if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
			return fmt.Errorf("failed to write blob field index: %w", err)
		}
		if err := binary.Write(buf, binary.LittleEndian, uint16(len(e.Value.([]byte)))); err != nil {
			return fmt.Errorf("failed to write blob length: %w", err)
		}
	case String:
		fieldParam := uint16(4)
		var strLen uint16

		if e.UTF32 {
			fieldParam = 3
		}

		switch e.Value.(type) {
		case string:
			strLen = uint16(utf8.RuneCountInString(e.Value.(string)))
		case []byte:
			strLen = uint16(len(e.Value.([]byte)) / 2)
			if e.UTF32 {
				strLen = uint16(len(e.Value.([]byte)) / 4)
			}
		default:
			return errors.New("invalid string data type")
		}

		if err := writeFieldHeader(10, fieldParam, buf); err != nil {
			return err
		}
		if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
			return fmt.Errorf("failed to write string field index: %w", err)
		}
		if err := binary.Write(buf, binary.LittleEndian, strLen); err != nil {
			return fmt.Errorf("failed to write string length: %w", err)
		}

		switch e.Value.(type) {
		case string:
			if e.UTF32 {
				utf32 := utils.UTF8toUTF32(e.Value.(string))
				if err := binary.Write(buf, binary.LittleEndian, utf32); err != nil {
					return fmt.Errorf("failed to write UTF-32 string: %w", err)
				}
			} else {
				utf16, _ := utils.UTF8toUTF16(e.Value.(string))
				if err := binary.Write(buf, binary.LittleEndian, utf16); err != nil {
					return fmt.Errorf("failed to write UTF-16 string: %w", err)
				}
			}
		case []byte:
			if err := binary.Write(buf, binary.LittleEndian, e.Value); err != nil {
				return fmt.Errorf("failed to write string data: %w", err)
			}
		default:
			return errors.New("invalid string data type")
		}
		return nil
	case DataSet:
		if err := writeFieldHeader(6, 1, buf); err != nil {
			return err
		}

		if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
			return fmt.Errorf("failed to write dataset field index: %w", err)
		}

		e.DataSet.RowCount = uint32(len(e.DataSet.Rows))
		if e.DataSet.RowCount == 0 {
			if err := binary.Write(buf, binary.LittleEndian, uint16(0)); err == nil {
				return nil
			}
		}

		if e.DataSet.RowCount > math.MaxUint16 {
			if err := binary.Write(buf, binary.LittleEndian, uint16(math.MaxUint16)); err != nil {
				return fmt.Errorf("failed to write dataset row count: %w", err)
			}
			if err := binary.Write(buf, binary.LittleEndian, e.DataSet.RowCount); err != nil {
				return fmt.Errorf("failed to write dataset row count: %w", err)
			}
		} else {
			if err := binary.Write(buf, binary.LittleEndian, uint16(e.DataSet.RowCount)); err != nil {
				return fmt.Errorf("failed to write dataset row count: %w", err)
			}
		}

		for i, row := range e.DataSet.Rows {
			e.DataSet.Rows[i].EntryCount = uint16(len(row.Entries))
			if err := binary.Write(buf, binary.LittleEndian, e.DataSet.Rows[i].EntryCount); err != nil {
				return fmt.Errorf("failed to write dataset row entry count: %w", err)
			}

			var keys []string
			for k := range row.Entries {
				keys = append(keys, k)
			}
			sort.Strings(keys)

			for _, k := range keys {
				entry := row.Entries[k]
				if !isGroupable(entry.Type) {
					if err := entry.Marshal(k, buf); err != nil {
						return err
					}
				}
			}

			groups := GroupByByteSize(row.Entries)
			for _, group := range groups {
				if err := group.Marshal(buf); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := binary.Write(buf, binary.LittleEndian, e.Value); err != nil {
		return fmt.Errorf("failed to write entry data: %w", err)
	}

	return nil
}

func (g *EntryGroup) Marshal(buf *bytes.Buffer) error {
	groupSize := uint16(len(g.Entries))
	groupByteSize := uint16(g.ByteSize)
	sortedEntries := g.SortedEntries()

	if err := writeFieldHeader(uint16(math.Log2(float64(groupByteSize))+1), groupSize, buf); err != nil {
		return err
	}

	entries := make([]IndexedEntry, 0, groupSize)
	for _, indexedEntry := range sortedEntries {
		entry := indexedEntry.Entry
		key := indexedEntry.Key
		if err := binary.Write(buf, binary.LittleEndian, Fields[key].Index); err != nil {
			return fmt.Errorf("failed to write entry index: %w", err)
		}
		entries = append(entries, IndexedEntry{Key: key, Entry: entry})
	}

	// this is kinda goofy
	for _, entry := range entries {
		entry := entry.Entry
		switch entry.Value.(type) {
		case int:
			entry.Value = uint64(entry.Value.(int))
		case int8:
			entry.Value = uint64(entry.Value.(int8))
		case int16:
			entry.Value = uint64(entry.Value.(int16))
		case int32:
			entry.Value = uint64(entry.Value.(int32))
		case int64:
			entry.Value = uint64(entry.Value.(int64))
		case uint:
			entry.Value = uint64(entry.Value.(uint))
		case uint8:
			entry.Value = uint64(entry.Value.(uint8))
		case uint16:
			entry.Value = uint64(entry.Value.(uint16))
		case uint32:
			entry.Value = uint64(entry.Value.(uint32))
		case uint64:
			entry.Value = uint64(entry.Value.(uint64))
		case float32:
			entry.Value = float64(entry.Value.(float32))
		case float64:
			entry.Value = float64(entry.Value.(float64))
		}

		switch entry.ByteSize {
		case 1:
			if err := binary.Write(buf, binary.LittleEndian, uint8(entry.Value.(uint64))); err != nil {
				return fmt.Errorf("failed to write entry data: %w", err)
			}
		case 2:
			if err := binary.Write(buf, binary.LittleEndian, uint16(entry.Value.(uint64))); err != nil {
				return fmt.Errorf("failed to write entry data: %w", err)
			}
		case 4:
			if err := binary.Write(buf, binary.LittleEndian, uint32(entry.Value.(uint64))); err != nil {
				return fmt.Errorf("failed to write entry data: %w", err)
			}
		case 8:
			if entry.Type == DateTime {
				low, high := utils.TimeToFiletime(entry.Value.(uint64))
				if err := binary.Write(buf, binary.LittleEndian, uint32(low)); err != nil {
					return fmt.Errorf("failed to write entry data: %w", err)
				}
				if err := binary.Write(buf, binary.LittleEndian, uint32(high)); err != nil {
					return fmt.Errorf("failed to write entry data: %w", err)
				}
				return nil
			}
			switch entry.Value.(type) {
			case float32:
				if err := binary.Write(buf, binary.LittleEndian, float64(entry.Value.(float32))); err != nil {
					return fmt.Errorf("failed to write entry data: %w", err)
				}
			case float64:
				if err := binary.Write(buf, binary.LittleEndian, float64(entry.Value.(float64))); err != nil {
					return fmt.Errorf("failed to write entry data: %w", err)
				}
			default:
				if err := binary.Write(buf, binary.LittleEndian, uint64(entry.Value.(uint64))); err != nil {
					return fmt.Errorf("failed to write entry data: %w", err)
				}
			}
		default:
			return fmt.Errorf("invalid byte size: %d", entry.ByteSize)
		}
	}
	return nil
}

func (g *EntryGroup) SortedEntries() []IndexedEntry {
	var sortedEntries []IndexedEntry
	for key, entry := range g.Entries {
		sortedEntries = append(sortedEntries, IndexedEntry{Key: key, Entry: &entry})
	}
	sort.Slice(sortedEntries, func(i, j int) bool {
		return sortedEntries[i].Key > sortedEntries[j].Key
	})
	return sortedEntries
}

func UnmarshalEntry(reader *bytes.Reader) (map[string]*Entry, error) {
	var entryHeader, headerType, headerParam uint16
	entries := make(map[string]*Entry)

	if err := binary.Read(reader, binary.LittleEndian, &entryHeader); err != nil {
		return nil, fmt.Errorf("failed to read entry header: %w", err)
	}
	headerType = entryHeader >> 12
	headerParam = entryHeader & 0x3F

	switch headerType {
	case 1, 2, 3, 4: // Everything else
		_entries := make([]IndexedEntry, 0, headerParam)
		for i := uint16(0); i < headerParam; i++ {
			var fieldIndex uint16
			if err := binary.Read(reader, binary.LittleEndian, &fieldIndex); err != nil {
				return nil, fmt.Errorf("failed to read field index: %w", err)
			}
			if fieldIndex >= uint16(len(FieldIndex)) {
				return nil, fmt.Errorf("invalid field index: %d", fieldIndex)
			}
			field := FieldIndex[fieldIndex]
			newEntry := &Entry{
				Type:     field.Type,
				ByteSize: int(math.Pow(2, float64(headerType-1))),
			}
			_entries = append(_entries, IndexedEntry{Key: field.Name, Entry: newEntry})
		}

		for i, entry := range _entries {
			var err error
			entry := entry.Entry
			switch headerType {
			case 1:
				var data uint8
				if err = binary.Read(reader, binary.LittleEndian, &data); err == nil {
					entry.Value = data
				}
			case 2:
				var data uint16
				if err = binary.Read(reader, binary.LittleEndian, &data); err == nil {
					entry.Value = data
				}
			case 3:
				var data uint32
				if err = binary.Read(reader, binary.LittleEndian, &data); err == nil {
					entry.Value = data
				}
			case 4:
				var data uint64
				if err = binary.Read(reader, binary.LittleEndian, &data); err == nil {
					entry.Value = data
				}
			default:
				return nil, fmt.Errorf("invalid header type: %d", headerType)
			}
			if err != nil {
				return nil, fmt.Errorf("failed to read entry data: %w", err)
			}
			entries[_entries[i].Key] = entry
		}
		return entries, nil
	case 5:
		return nil, errors.New("unimplemented case 5")
	case 6: // DataSet
		var fieldIndex uint16
		if err := binary.Read(reader, binary.LittleEndian, &fieldIndex); err != nil {
			return nil, fmt.Errorf("failed to read field index: %w", err)
		}
		if fieldIndex >= uint16(len(FieldIndex)) {
			return nil, fmt.Errorf("invalid field index: %d", fieldIndex)
		}
		field := FieldIndex[fieldIndex]
		entries[field.Name] = &Entry{Type: DataSet}

		var rowCount uint32
		var rowCount16 uint16
		if err := binary.Read(reader, binary.LittleEndian, &rowCount16); err != nil {
			return nil, fmt.Errorf("failed to read row count: %w", err)
		}
		rowCount = uint32(rowCount16)

		if rowCount16 == math.MaxUint16 {
			if err := binary.Read(reader, binary.LittleEndian, &rowCount); err != nil {
				return nil, fmt.Errorf("failed to read row count: %w", err)
			}
		}

		rows := []Row{}
		for len(rows) < int(rowCount) {
			var entryCount uint16
			if err := binary.Read(reader, binary.LittleEndian, &entryCount); err != nil {
				return nil, fmt.Errorf("failed to read entry count: %w", err)
			}

			rowEntries := make(map[string]*Entry)
			i := 0
			for i < int(entryCount) {
				_rowEntries, err := UnmarshalEntry(reader)
				if err != nil {
					return nil, err
				}

				i += len(_rowEntries)
				for key, entry := range _rowEntries {
					rowEntries[key] = entry
				}
			}

			rows = append(rows, Row{
				EntryCount: entryCount,
				Entries:    rowEntries,
			})
		}
		entries[field.Name].DataSet = RowSet{
			RowCount: rowCount,
			Rows:     rows,
		}
		return entries, nil
	case 7: // GUID
		var fieldIndex uint16
		if err := binary.Read(reader, binary.LittleEndian, &fieldIndex); err != nil {
			return nil, fmt.Errorf("failed to read field index: %w", err)
		}
		if fieldIndex >= uint16(len(FieldIndex)) {
			return nil, fmt.Errorf("invalid field index: %d", fieldIndex)
		}
		field := FieldIndex[fieldIndex]
		entries[field.Name] = &Entry{Type: Guid}

		if headerParam != 1 {
			var length uint16
			if err := binary.Read(reader, binary.LittleEndian, &length); err != nil {
				return nil, fmt.Errorf("failed to read guid length: %w", err)
			}

			if length == 0 {
				return nil, errors.New("guid length is zero")
			}
		}

		entries[field.Name].Value = make([]byte, 16)
		dataBytes, ok := entries[field.Name].Value.([]byte)
		if !ok {
			return nil, errors.New("invalid data type")
		}
		if err := binary.Read(reader, binary.LittleEndian, &dataBytes); err != nil {
			return nil, fmt.Errorf("failed to read guid data: %w", err)
		}
		return entries, nil
	case 8: // Blob
		var fieldIndex uint16
		if err := binary.Read(reader, binary.LittleEndian, &fieldIndex); err != nil {
			return nil, fmt.Errorf("failed to read field index: %w", err)
		}
		if fieldIndex >= uint16(len(FieldIndex)) {
			return nil, fmt.Errorf("invalid field index: %d", fieldIndex)
		}
		field := FieldIndex[fieldIndex]
		entries[field.Name] = &Entry{Type: Blob}

		var length uint16
		if err := binary.Read(reader, binary.LittleEndian, &length); err != nil {
			return nil, fmt.Errorf("failed to read blob length: %w", err)
		}

		if length == 0 {
			return nil, errors.New("blob length is zero")
		}

		entries[field.Name].Value = make([]byte, length)
		dataBytes, ok := entries[field.Name].Value.([]byte)
		if !ok {
			return nil, errors.New("invalid data type")
		}
		if err := binary.Read(reader, binary.LittleEndian, &dataBytes); err != nil {
			return nil, fmt.Errorf("failed to read blob data: %w", err)
		}
		return entries, nil
	case 9:
		return nil, errors.New("unimplemented case 9")
	case 10: // String
		var fieldIndex uint16
		if err := binary.Read(reader, binary.LittleEndian, &fieldIndex); err != nil {
			return nil, fmt.Errorf("failed to read field index: %w", err)
		}
		if fieldIndex >= uint16(len(FieldIndex)) {
			return nil, fmt.Errorf("invalid field index: %d", fieldIndex)
		}
		field := FieldIndex[fieldIndex]
		entries[field.Name] = &Entry{Type: String}

		var length uint16
		var str []byte
		if err := binary.Read(reader, binary.LittleEndian, &length); err != nil {
			return nil, fmt.Errorf("failed to read string length: %w", err)
		}

		if length == 0 {
			str = []byte{}
			entries[field.Name].Value = str
			return entries, nil
		}

		switch headerParam {
		case 3: // UTF-32
			entries[field.Name].UTF32 = true
			str = make([]byte, length*4)
			if err := binary.Read(reader, binary.LittleEndian, &str); err != nil {
				return nil, fmt.Errorf("failed to read string data: %w", err)
			}
		default: // UTF-16
			str = make([]byte, length*2)
			if err := binary.Read(reader, binary.LittleEndian, &str); err != nil {
				return nil, fmt.Errorf("failed to read string data: %w", err)
			}
		}
		entries[field.Name].Value = str
		return entries, nil
	default:
		return nil, fmt.Errorf("invalid header type: %d", headerType)
	}
}

func writeFieldHeader(headerType, headerParam uint16, buf *bytes.Buffer) error {
	fieldHeader := (headerType << 12) | headerParam
	if err := binary.Write(buf, binary.LittleEndian, fieldHeader); err != nil {
		return fmt.Errorf("failed to write field header: %w", err)
	}
	return nil
}

func GroupByByteSize(entries map[string]*Entry) []EntryGroup {
	groupMap := make(map[int]EntryGroup)
	for key, entry := range entries {
		if isGroupable(entry.Type) {
			group, exists := groupMap[entry.ByteSize]
			if !exists {
				group = EntryGroup{
					ByteSize: entry.ByteSize,
					Entries:  make(map[string]Entry),
				}
			}
			group.Entries[key] = *entry
			groupMap[entry.ByteSize] = group
		}
	}

	// Convert map to a slice for sorting
	var groups []EntryGroup
	for _, group := range groupMap {
		groups = append(groups, group)
	}

	// Sort groups by ByteSize
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].ByteSize < groups[j].ByteSize
	})

	return groups
}

func isGroupable(t FieldType) bool {
	switch t {
	case DataSet, String, Blob, Guid:
		return false
	default:
		return true
	}
}

func alignBytes(minBytes int) int {
	switch {
	case minBytes <= 1:
		return 1
	case minBytes <= 2:
		return 2
	case minBytes <= 4:
		return 4
	default:
		return 8
	}
}

// goofy
func calculateByteSize(value interface{}) int {
	var bitLength int

	switch v := value.(type) {
	case uint8:
		bitLength = bits.Len8(v)
	case uint16:
		bitLength = bits.Len16(v)
	case uint32:
		bitLength = bits.Len32(v)
	case uint64:
		bitLength = bits.Len64(v)
	case int8:
		bitLength = bits.Len8(uint8(v))
	case int16:
		bitLength = bits.Len16(uint16(v))
	case int32:
		bitLength = bits.Len32(uint32(v))
	case int64:
		bitLength = bits.Len64(uint64(v))
	case int: // assuming int is either 32 or 64 bits
		bitLength = bits.Len(uint(v))
	case float32:
		bitLength = bits.Len32(math.Float32bits(v))
	case float64:
		bitLength = bits.Len64(math.Float64bits(v))
	default:
		//log.Printf("Unsupported type %T\n", v)
		return 0
	}

	minBytes := (bitLength + 7) / 8 // Calculate byte size, rounding up.
	return alignBytes(minBytes)
}
