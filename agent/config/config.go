package config

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"slices"
	"strconv"
)

type paramType uint8

const (
	ConfigParamNetworkInterface paramType = 1
	ConfigParamSharedFilesDir   paramType = 2
)

type configParam struct {
	Type paramType
	Data []byte
}

type Config struct {
	Version          uint8
	NetworkInterface string
	SharedFilesDir   string
}

// Magic bytes for the start of the config
// This is stored reversed so that we don't get false positives when searching the executable file itself
// since this hardcoded byte array here would be found by searchBackwards.
var configMagic = []byte{0x45, 0x16, 0x7a, 0xb9}

var config *Config

func init() {
	// Reverse the magic bytes
	slices.Reverse(configMagic)
}

func Load(file string) error {
	var c *Config
	var filepath string
	shouldLoadFromExecutable := file == ""

	if shouldLoadFromExecutable {
		slog.Info("Loading config from executable")
		p, err := os.Executable()
		if err != nil {
			return fmt.Errorf("failed to get executable path: %w", err)
		}
		filepath = p
	} else {
		filepath = file
		slog.Info("Loading config from file: " + filepath)
	}

	c, err := loadFromFile(filepath, shouldLoadFromExecutable)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	config = c
	return nil
}

func Get() *Config {
	if config == nil {
		panic("Configuration is not loaded. Call Load() first.")
	}
	return config
}

func loadFromFile(filename string, searchForMagic bool) (*Config, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if searchForMagic {
		pos, err := searchBackwards(f, configMagic)
		if err != nil {
			return nil, fmt.Errorf("failed to find config position from magic bytes, %w", err)
		}

		slog.Debug("Found config at position: " + strconv.Itoa(int(pos)))

		_, err = f.Seek(pos, io.SeekStart)
		if err != nil {
			return nil, err
		}
	}

	c, err := processConfig(f)
	if err != nil {
		return nil, err
	}

	return c, nil
}

// Process the config from inside a file.
// The file position should already be at the start of the magic bytes.
func processConfig(f *os.File) (*Config, error) {
	// Check magic
	// This is partially redundant since it's already checked in loadFromExecutable via searchBackwards,
	// but it's needed for loadFromFile.
	conf := &Config{}
	magic := make([]byte, len(configMagic))
	n, err := f.Read(magic)
	if err != nil {
		return nil, err
	}
	if n != len(configMagic) {
		return nil, fmt.Errorf("could not read full config magic (read %d, expected %d)", n, len(configMagic))
	}
	if !bytes.Equal(magic, configMagic) {
		return nil, fmt.Errorf("invalid config magic %v", magic)
	}

	// Version (must be 1)
	version := make([]byte, 1)
	n, err = f.Read(version)
	if err != nil {
		return nil, fmt.Errorf("failed to read config version, %w", err)
	}
	if n != 1 {
		return nil, fmt.Errorf("could not read full config version (read %d, expected 1)", n)
	}
	if version[0] != 1 {
		return nil, fmt.Errorf("invalid config version %d", version[0])
	}
	conf.Version = version[0]
	slog.Debug("Config version: " + strconv.Itoa(int(conf.Version)))

	// Read config length
	configLengthBytes := make([]byte, 2)
	n, err = f.Read(configLengthBytes)
	if err != nil {
		return nil, err
	}
	if n != 2 {
		return nil, fmt.Errorf("could not read full config length (read %d, expected 2)", n)
	}
	configLength := binary.LittleEndian.Uint16(configLengthBytes)
	slog.Debug("Config length: " + strconv.Itoa(int(configLength)))

	// Read config data
	configBytes := make([]byte, configLength)
	n, err = f.Read(configBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to read config data, %w", err)
	}
	if n != int(configLength) {
		return nil, fmt.Errorf("could not read full config (read %d, expected %d)", n, configLength)
	}

	params, err := parseParams(configBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config params, %w", err)
	}

	for _, param := range params {
		switch param.Type {
		case ConfigParamNetworkInterface:
			conf.NetworkInterface = string(param.Data)
			slog.Debug("Network interface: " + conf.NetworkInterface)
		case ConfigParamSharedFilesDir:
			conf.SharedFilesDir = string(param.Data)
			slog.Debug("Shared files dir: " + conf.SharedFilesDir)
		}
	}

	return conf, nil
}

// parseParams parses the config parameters from a byte array.
// The byte array should only include the parameters data, not the config header.
// Returns a slice of configParam containing all the parameters.
func parseParams(data []byte) ([]configParam, error) {
	reader := bytes.NewReader(data)
	params := make([]configParam, 0)

	// Define vars here so that they can be reused
	typ := make([]byte, 1)
	length := make([]byte, 2)

	for reader.Len() > 0 {
		n, err := reader.Read(typ)
		if err != nil {
			return nil, fmt.Errorf("failed to read %d bytes forconfig param type, %w", len(typ), err)
		}
		if n != 1 {
			return nil, fmt.Errorf("could not read config param type (read %d, expected %d)", n, len(typ))
		}

		n, err = reader.Read(length)
		if err != nil {
			return nil, fmt.Errorf("failed to read %d bytes for config param length, %w", len(length), err)
		}
		if n != 2 {
			return nil, fmt.Errorf("could not read config param length (read %d, expected %d)", n, len(length))
		}

		paramLength := binary.LittleEndian.Uint16(length)
		paramData := make([]byte, paramLength)
		n, err = reader.Read(paramData)
		if err != nil {
			return nil, fmt.Errorf("failed to read %d bytes for config param data, %w", len(paramData), err)
		}
		if n != int(paramLength) {
			return nil, fmt.Errorf("could not read config param (read %d, expected %d)", n, paramLength)
		}

		params = append(params, configParam{
			Type: paramType(typ[0]),
			Data: paramData,
		})
	}
	return params, nil
}

// searchBackwards searches for a byte sequence from the end of a file.
// Returns the offset from the start of the file where the sequence was found.
// Returns -1 and error if sequence is not found or other error occurs.
func searchBackwards(file *os.File, sequence []byte) (int64, error) {
	// Default buffer size for reading chunks
	const defaultBufferSize = 4096

	if len(sequence) == 0 {
		return -1, errors.New("empty sequence")
	}

	// Get file size
	fileInfo, err := file.Stat()
	if err != nil {
		return -1, err
	}
	fileSize := fileInfo.Size()

	// Buffer size should be at least twice the sequence length
	bufferSize := defaultBufferSize
	if bufferSize < len(sequence)*2 {
		bufferSize = len(sequence) * 2
	}

	// Initialize buffer
	buffer := make([]byte, bufferSize)

	// Start from the end of the file
	var position = fileSize

	for position > 0 {
		// Calculate read size and position
		readSize := int64(bufferSize)
		if position < int64(bufferSize) {
			readSize = position
		}
		position -= readSize

		// Seek to position
		_, err = file.Seek(position, io.SeekStart)
		if err != nil {
			return -1, err
		}

		// Read chunk
		n, err := io.ReadFull(file, buffer[:readSize])
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
			return -1, err
		}

		// Search in current buffer
		chunk := buffer[:n]
		index := bytes.LastIndex(chunk, sequence)

		if index != -1 {
			return position + int64(index), nil
		}

		// If we might have missed a match spanning chunks, move back by sequence length - 1
		if position > 0 {
			position += int64(len(sequence) - 1)
		}
	}

	return -1, errors.New("sequence not found")
}

func (c *Config) Marshal() ([]byte, error) {
	buf := &bytes.Buffer{}
	paramsBuf := &bytes.Buffer{}

	// Magic
	buf.Write(configMagic)

	// Version
	err := buf.WriteByte(c.Version)
	if err != nil {
		return nil, err
	}

	// Generate params (need to do this first so we can calculate the size)
	err = writeParam(paramsBuf, ConfigParamNetworkInterface, c.NetworkInterface)
	if err != nil {
		return nil, err
	}

	err = writeParam(paramsBuf, ConfigParamSharedFilesDir, c.SharedFilesDir)
	if err != nil {
		return nil, err
	}

	// Size
	err = binary.Write(buf, binary.LittleEndian, uint16(paramsBuf.Len()))
	if err != nil {
		return nil, err
	}

	// Write params
	buf.Write(paramsBuf.Bytes())

	return buf.Bytes(), nil
}

func writeParam(buf *bytes.Buffer, typ paramType, v any) error {
	// Write type
	buf.WriteByte(byte(typ))

	if str, ok := v.(string); ok {
		// Write length
		if len(str) > math.MaxUint16 {
			return fmt.Errorf("data length too long: %d > %d", len(str), math.MaxUint16)
		}
		err := binary.Write(buf, binary.LittleEndian, uint16(len(str)))
		if err != nil {
			return err
		}

		// Write data
		n, _ := buf.WriteString(str)
		if n != len(str) {
			return errors.New("failed to write string")
		}
	} else {
		return fmt.Errorf("unsupported param type for: %d", typ)
	}

	return nil
}
