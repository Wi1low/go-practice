package dict

import (
	"errors"
	"strings"
)

type POS string

const (
	POSNone        = "none"
	POSNoun        = "noun"
	POSVerb        = "verb"
	POSAdjective   = "adjective"
	POSAdverb      = "adverb"
	POSPreposition = "preposition"
)

func StringToPOS(s string) POS {
	switch s {
	case "noun":
		return POSNoun
	case "verb":
		return POSVerb
	case "adjective":
		return POSAdjective
	case "adverb":
		return POSAdverb
	case "preposition":
		return POSPreposition
	default:
		return POSNone
	}
}

type Entry struct {
	// 英语单词
	Word string `json:"word"`

	// 中文翻译
	Translation string `json:"translation"`

	// "noun"、"verb"、"adjective"、"adverb"、"preposition"
	PartOfSpeech POS `json:"part_of_speech"`

	// 例句列表
	Examples []string `json:"examples,omitempty"`

	// 1-5
	Difficulty int `json:"difficulty"`
}

func NewEntry(word, translation string, pos POS, examples []string, hlevel int) *Entry {
	return &Entry{
		Word:         word,
		Translation:  translation,
		PartOfSpeech: pos,
		Examples:     examples,
		Difficulty:   hlevel,
	}
}
func (e *Entry) Validate() error {
	if strings.Trim(e.Word, " ") == "" {
		return errors.New("the word must not be empty")
	}

	if strings.Trim(e.Translation, " ") == "" {
		return errors.New("the translation must not be empty")
	}

	switch e.PartOfSpeech {
	case POSNoun,
		POSAdjective,
		POSVerb,
		POSAdverb,
		POSPreposition:
	default:
		return errors.New("the word of part of speech is invaild")
	}

	if e.Difficulty < 1 || e.Difficulty > 5 {
		return errors.New("the difficulty level of word has to between 1 and 5")
	}

	return nil
}
