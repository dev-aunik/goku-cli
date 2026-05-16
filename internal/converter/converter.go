package converter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Data map[string]any
}

func ConvertFile(inputPath string, outputFormat string, outputPath string) (string, []byte, error) {
	inputFormat, err := getFileFormat(inputPath)
	if err != nil {
		return "", nil, err
	}

	outputFormat, err = getFormatName(outputFormat)
	if err != nil {
		return "", nil, err
	}

	if inputFormat == outputFormat {
		return "", nil, fmt.Errorf("requested output must be different from input format: %s", inputFormat)
	}

	fileData, err := os.ReadFile(inputPath)
	if err != nil {
		return "", nil, fmt.Errorf("read input file: %w", err)
	}

	var config Config
	if inputFormat == "json" {
		err = json.Unmarshal(fileData, &config.Data)
	} else {
		err = yaml.Unmarshal(fileData, &config.Data)
	}
	if err != nil {
		return "", nil, fmt.Errorf("parse %s file: %w", inputFormat, err)
	}

	var outputData []byte
	if outputFormat == "json" {
		outputData, err = json.MarshalIndent(config.Data, "", "  ")
	} else {
		outputData, err = yaml.Marshal(config.Data)
	}
	if err != nil {
		return "", nil, fmt.Errorf("create %s output: %w", outputFormat, err)
	}

	if outputPath == "" {
		outputPath = makeOutputPath(inputPath, outputFormat)
	}

	folder := filepath.Dir(outputPath)
	if folder != "." {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			return "", nil, fmt.Errorf("create output folder: %w", err)
		}
	}

	if err := os.WriteFile(outputPath, outputData, 0o644); err != nil {
		return "", nil, fmt.Errorf("write output file: %w", err)
	}

	return outputPath, outputData, nil
}

func getFileFormat(path string) (string, error) {
	ext := filepath.Ext(path)
	return getFormatName(ext)
}

func getFormatName(format string) (string, error) {
	format = strings.TrimSpace(strings.ToLower(format))
	format = strings.TrimPrefix(format, ".")

	if format == "yml" {
		format = "yaml"
	}

	if format != "json" && format != "yaml" {
		return "", fmt.Errorf("unsupported format %q; use json or yaml", format)
	}

	return format, nil
}

func makeOutputPath(inputPath string, outputFormat string) string {
	ext := filepath.Ext(inputPath)
	fileName := strings.TrimSuffix(filepath.Base(inputPath), ext)

	return filepath.Join(filepath.Dir(inputPath), fileName+"."+outputFormat)
}
