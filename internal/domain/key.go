package domain

type LabelLocation string

const (
	LabelLocationTop    LabelLocation = "top"
	LabelLocationCenter LabelLocation = "center"
	LabelLocationBottom LabelLocation = "bottom"
)

type Icon struct {
	Src  string `yaml:"src"`
	Size int    `yaml:"size"`
}

type Label struct {
	Text     string        `yaml:"text,omitempty"`
	Location LabelLocation `yaml:"location"`
}

type Key struct {
	Icon   *Icon   `yaml:"icon,omitempty"`
	Label  *Label  `yaml:"label,omitempty"`
	Action *Action `yaml:"action,omitempty"`
}
