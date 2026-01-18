package domain

type ActionType string

const (
	ActionTypePress      ActionType = "press"
	ActionTypeEvent      ActionType = "event"
	ActionTypeNavigation ActionType = "navigation"
)

type Action struct {
	Type   ActionType `yaml:"type"`
	Cmd    string     `yaml:"cmd,omitempty"`
	Time   int        `yaml:"time,omitempty"`
	Output bool       `yaml:"output,omitempty"`
	Board  int        `yaml:"board,omitempty"`
}
