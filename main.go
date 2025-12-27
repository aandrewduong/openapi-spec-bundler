package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <input_file> <output_file>")
		os.Exit(1)
	}

	inputFile, err := filepath.Abs(os.Args[1])
	if err != nil {
		log.Fatalf("Error getting absolute path for input: %v", err)
	}
	outputFile := os.Args[2]

	// 1. Read and parse the entry file
	data, err := loadFile(inputFile)
	if err != nil {
		log.Fatalf("Error loading input file: %v", err)
	}

	// 2. Recursively resolve references
	bundled, err := resolveRefs(data, filepath.Dir(inputFile), make(map[string]interface{}))
	if err != nil {
		log.Fatalf("Error resolving references: %v", err)
	}

	// 3. Write output
	err = writeOutputFile(outputFile, bundled)
	if err != nil {
		log.Fatalf("Error writing output file: %v", err)
	}

	fmt.Printf("Successfully bundled %s into %s\n", os.Args[1], outputFile)
}

// loadFile reads a file and parses it as YAML/JSON into an interface{}
func loadFile(path string) (interface{}, error) {
	content, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var data interface{}
	err = yaml.Unmarshal(content, &data)
	if err != nil {
		return nil, err
	}

	return data, nil
}

// resolveRefs recursively walks the data and replaces $ref with file content
func resolveRefs(data interface{}, baseDir string, cache map[string]interface{}) (interface{}, error) {
	switch v := data.(type) {
	case map[string]interface{}:
		// Check if this map is a $ref
		if ref, ok := v["$ref"].(string); ok {
			// Only handle local file refs (not internal #/components/... or remote http://)
			if !strings.HasPrefix(ref, "#") && !strings.HasPrefix(ref, "http") {
				refPath := filepath.Join(baseDir, ref)
				absRefPath, err := filepath.Abs(refPath)
				if err != nil {
					return nil, err
				}

				// Check cache to avoid redundant loads and basic circularity
				if cached, ok := cache[absRefPath]; ok {
					return cached, nil
				}

				refData, err := loadFile(absRefPath)
				if err != nil {
					return nil, fmt.Errorf("failed to load ref %s: %v", ref, err)
				}

				// Recursively resolve refs in the loaded file
				resolved, err := resolveRefs(refData, filepath.Dir(absRefPath), cache)
				if err != nil {
					return nil, err
				}

				cache[absRefPath] = resolved
				return resolved, nil
			}
		}

		// Otherwise, recurse into map values
		newMap := make(map[string]interface{})
		for k, val := range v {
			resolvedVal, err := resolveRefs(val, baseDir, cache)
			if err != nil {
				return nil, err
			}
			newMap[k] = resolvedVal
		}
		return newMap, nil

	case []interface{}:
		// Recurse into array elements
		newSlice := make([]interface{}, len(v))
		for i, val := range v {
			resolvedVal, err := resolveRefs(val, baseDir, cache)
			if err != nil {
				return nil, err
			}
			newSlice[i] = resolvedVal
		}
		return newSlice, nil

	default:
		return v, nil
	}
}

func writeOutputFile(path string, data interface{}) error {
	// Create output directory if it doesn't exist
	outputDir := filepath.Dir(path)
	if _, err := os.Stat(outputDir); os.IsNotExist(err) {
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			return err
		}
	}

	var output []byte
	var err error

	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".json" {
		output, err = json.MarshalIndent(data, "", "  ")
	} else {
		output, err = yaml.Marshal(data)
	}

	if err != nil {
		return err
	}

	return ioutil.WriteFile(path, output, 0644)
}
