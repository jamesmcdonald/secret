package secret

import (
	"encoding/json"
	"fmt"

	"github.com/pelletier/go-toml/v2"
	"go.yaml.in/yaml/v3"
)

type Format string

const (
	FormatYAML Format = "yaml"
	FormatJSON Format = "json"
	FormatTOML Format = "toml"
)

func (s *Secret) Marshal(format Format) ([]byte, error) {
	var out []byte
	var err error
	switch format {
	case FormatYAML:
		out, err = yaml.Marshal(s.data)
	case FormatTOML:
		out, err = toml.Marshal(s.data)
	case FormatJSON:
		out, err = json.MarshalIndent(s.data, "", "  ")
		out = append(out, '\n')
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
	if err != nil {
		return out, err
	}
	return out, nil
}

func (s *Secret) Unmarshal(format Format, data []byte) error {
	switch format {
	case FormatYAML:
		return yaml.Unmarshal(data, &s.data)
	case FormatTOML:
		return toml.Unmarshal(data, &s.data)
	case FormatJSON:
		return json.Unmarshal(data, &s.data)
	}
	return fmt.Errorf("unsupported format: %s", format)
}
