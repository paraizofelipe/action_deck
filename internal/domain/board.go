package domain

type Board struct {
	Name  string `yaml:"name"`
	Order int    `yaml:"order"`
	Keys  []Key  `yaml:"keys,omitempty"`
}
