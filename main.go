package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"text/template"

	sprig "github.com/Masterminds/sprig/v3"
	yaml "github.com/goccy/go-yaml"
	flag "github.com/spf13/pflag"
)

var (
	inputDir    string
	outputDir   string
	templateDir string
)

func parseFlags() {
	flag.StringVarP(&inputDir, "input", "i", "input", "The directory containing all input JSON or YAML data.")
	flag.StringVarP(&outputDir, "output", "o", "output", "The directory to write all generated files to.")
	flag.StringVarP(&templateDir, "templates", "t", "templates", "The directory containing all template files.")
	flag.Parse()
}

// getEnvInput reads all environment variables and adds them to the data map.
func getEnvInput(data *map[string]any) error {
	ed := make(map[string]string)
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := parts[0]
		value := parts[1]
		ed[key] = value
	}

	(*data)["env"] = ed
	return nil
}

// getFileInput reads all JSON and YAML files from the input directory and adds their contents to the data map.
func getFileInput(data *map[string]any) error {
	filesystem := os.DirFS(inputDir)

	// Walk through the input directory
	err := fs.WalkDir(filesystem, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() { // Skip directories
			return nil
		}
		// Return nil for non-JSON/YAML files
		if !(strings.HasSuffix(path, ".json") || strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml")) {
			return nil
		}

		// Read file content
		content, err := fs.ReadFile(filesystem, path)
		if err != nil {
			return err
		}

		fd := make(map[string]any)

		// Parse file content based on extension
		if strings.HasSuffix(path, ".json") {
			err = json.Unmarshal(content, &fd)
			if err != nil {
				return err
			}
		} else if strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml") {
			err = yaml.Unmarshal(content, &fd)
			if err != nil {
				return err
			}
		} else {
			// Unsupported file type
			return nil
		}

		// Replace all dots in the path with underscores for keying
		path = strings.ReplaceAll(path, ".", "_")

		// Store the parsed data
		(*data)[path] = fd
		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

// getInput aggregates data from environment variables and input files.
func getInput() (map[string]any, error) {
	data := make(map[string]any)

	err := getEnvInput(&data)
	if err != nil {
		return nil, fmt.Errorf("error getting environment variables: %w", err)
	}

	err = getFileInput(&data)
	if err != nil {
		return nil, fmt.Errorf("error getting file input: %w", err)
	}

	return data, nil
}

// getTemplates reads all template files from the template directory.
func getTemplates() (map[string]string, error) {
	templates := make(map[string]string)

	filesystem := os.DirFS(templateDir)

	// Walk through the template directory
	err := fs.WalkDir(filesystem, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() { // Skip directories
			return nil
		}

		// Read file content
		content, err := fs.ReadFile(filesystem, path)
		if err != nil {
			return err
		}

		// Store the template content
		templates[path] = string(content)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get templates: %w", err)
	}

	return templates, nil
}

// fillTemplates fills the provided templates with the given data.
func fillTemplates(templates map[string]string, data map[string]any) (map[string]string, error) {
	filledTemplates := make(map[string]string)

	roottm := template.New("root").Funcs(sprig.FuncMap())
	// Iterate over each template
	for name, tmpl := range templates {
		// Parse the template

		tm, err := roottm.Parse(tmpl)
		if err != nil {
			return nil, fmt.Errorf("error parsing template: %w", err)
		}

		// Execute the template with the provided data
		var filled strings.Builder
		err = tm.Execute(&filled, data)
		if err != nil {
			return nil, fmt.Errorf("error executing template: %w", err)
		}

		// Store the filled template
		filledTemplates[name] = filled.String()
	}

	return filledTemplates, nil
}

// writeOutput writes the filled templates to the output directory.
func writeOutput(filledTemplates map[string]string) error {
	// Ensure output directory exists
	err := os.MkdirAll(outputDir, os.ModePerm)
	if err != nil {
		return err
	}

	// Ensure the directory for the output file exists
	err = os.MkdirAll(outputDir, os.ModePerm)
	if err != nil {
		return err
	}

	// Write each filled template to the output directory
	for name, content := range filledTemplates {
		outputPath := path.Join(outputDir, name)

		// Write the filled content to the output file
		err = os.WriteFile(outputPath, []byte(content), 0644)
		if err != nil {
			return err
		}
	}

	return nil
}

func main() {
	// Parse command-line flags
	parseFlags()

	// Get input data
	data, err := getInput()
	if err != nil {
		fmt.Println(err)
		return
	}

	// Get templates
	templates, err := getTemplates()
	if err != nil {
		fmt.Println(err)
		return
	}

	// Fill templates with data
	filledTemplates, err := fillTemplates(templates, data)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Write output files
	err = writeOutput(filledTemplates)
	if err != nil {
		fmt.Println(err)
		return
	}
}
