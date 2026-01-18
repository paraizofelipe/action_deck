package domain

type DeckConfig struct {
	Boards []Board `yaml:"boards"`
}

type Deck struct {
	Deck DeckConfig `yaml:"deck"`
}
