# OpenAPI Spec Bundler

A utility tool to bundle multi-file OpenAPI specifications into a single, consolidated specification. It recursively resolves and inlines external `$ref` pointers, making it easier to distribute or use your API definitions with tools that don't support multi-file specs.

## Getting Started

### Prerequisites

- [Go](https://go.dev/doc/install) 1.18 or higher.

### Installation

Clone the repository to your local machine:

```bash
git clone https://github.com/andrewduong/openapi-spec-bundler.git
cd openapi-spec-bundler
```

## Usage

Run the bundler by providing an input entry file and a desired output path:

```bash
# Bundle a YAML specification
go run main.go examples/openapi.yaml dist/bundled.yaml

# Bundle a JSON specification
go run main.go examples/json/openapi.json dist/bundled.json
```

The tool will detect the format based on the file extension and produce a consolidated file in the `dist/` directory.


## How It Works

The bundler performs a recursive walk of the specification's data structure. When it encounters a `$ref` key pointing to a local file (e.g., `$ref: './schemas/User.yaml'`), it:
1. Resolves the absolute path of the referenced file.
2. Loads and parses the content.
3. Recursively resolves any references within that file.
4. Replaces the original `$ref` object with the fully resolved content.

## CI/CD Integration

### Jenkins

You can easily integrate this bundler into a Jenkins pipeline:

```groovy
pipeline {
    agent { docker { image 'golang:1.21-alpine' } }
    stages {
        stage('Bundle Spec') {
            steps {
                sh 'go run main.go examples/openapi.yaml dist/bundled.yaml'
                archiveArtifacts artifacts: 'dist/bundled.yaml'
            }
        }
    }
}
```

### GitHub Actions

Alternatively, using GitHub Actions:

```yaml
jobs:
  bundle:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      - run: go run main.go examples/openapi.yaml dist/bundled.yaml
      - uses: actions/upload-artifact@v3
        with:
          name: bundled-spec
          path: dist/bundled.yaml
```

## License

MIT