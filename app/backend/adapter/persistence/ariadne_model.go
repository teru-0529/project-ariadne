package persistence

import (
	"bytes"
	"fmt"

	"github.com/teru-0529/project-ariadne/app/backend/appbase"
	"gopkg.in/yaml.v3"
)

const ariadneTitle = "ARIADNE"
const schemaVersion = 0

// SECTION: Ariadne

// TYPE:
type ariadne struct {
	Title         *string    `yaml:"title"`
	SchemaVersion *int       `yaml:"schemaVersion"`
	Elements      *elements  `yaml:"elements"`
	Services      *[]service `yaml:"services"`
}

// FUNCTION: Constructor
func newAriadne() *ariadne {
	title := ariadneTitle
	version := schemaVersion

	return &ariadne{
		Title:         &title,
		SchemaVersion: &version,
		Elements:      &elements{},
		Services:      &[]service{},
	}
}

// SECTION: Elements

// TYPE:
type elements struct{}

// SECTION: Service

// TYPE:
type service struct {
	ID   *string `yaml:"id"`
	Name *string `yaml:"name"`
	DB   *db     `yaml:"db"`
	API  *api    `yaml:"api"`
}

// SECTION: DB

// TYPE:
type db struct{}

// SECTION: API

// TYPE:
type api struct{}

// SECTION: YAML Conversion

// FUNCTION: Private Function
func encodeAriadne(source *ariadne) ([]byte, error) {
	var buffer bytes.Buffer

	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)

	if err := encoder.Encode(source); err != nil {
		return nil, fmt.Errorf("%w: %w", appbase.ErrUnexpectedError, err)
	}

	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("%w: %w", appbase.ErrUnexpectedError, err)
	}

	return buffer.Bytes(), nil
}

// FUNCTION: Private Function
func decodeAriadne(data []byte) (*ariadne, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	var result ariadne
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("%w: %w", appbase.ErrInvalidData, err)
	}

	return &result, nil
}

// SECTION: Header Validation

// FUNCTION: Private Function
func validateHeader(source *ariadne) error {
	if source.Title == nil {
		return fmt.Errorf("%w: title: required field is missing", appbase.ErrInvalidData)
	}

	if *source.Title != ariadneTitle {
		return fmt.Errorf("%w: title: must be %s", appbase.ErrInvalidData, ariadneTitle)
	}

	if source.SchemaVersion == nil {
		return fmt.Errorf("%w: schemaVersion: required field is missing", appbase.ErrInvalidData)
	}

	if *source.SchemaVersion != schemaVersion {
		return &appbase.UnsupportedSchemaVersionError{
			ActualVersion:     *source.SchemaVersion,
			SupportedVersions: []int{schemaVersion},
		}
	}

	return nil
}
