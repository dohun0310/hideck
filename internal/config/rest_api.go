package config

import yaml "go.yaml.in/yaml/v3"

// RESTAPIConfig controls whether REST API keys are accepted. Web sessions are
// not affected, because the console itself uses the REST API.
type RESTAPIConfig struct {
	Enabled bool `mapstructure:"enabled" json:"enabled"`
}

func UpdateRESTAPIInFile(path string, cfg RESTAPIConfig) error {
	return updateConfigInFile(path, func(root *yaml.Node) error {
		node := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		setMapBool(node, "enabled", cfg.Enabled)
		setMapNode(root, "rest_api", node)
		return nil
	})
}
