package models

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/model"
)

const (
	PosVerb      = "verb"
	PosNoun      = "noun"
	PosAdjective = "adjective"
	PosAdverb    = "adverb"
	PosIdiom     = "idiom"
)

var ValidPartsOfSpeech = []string{
	PosVerb,
	PosNoun,
	PosAdjective,
	PosAdverb,
	PosIdiom,
}

func NormalizePartOfSpeech(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func IsValidPartOfSpeech(raw string) bool {
	return slices.Contains(ValidPartsOfSpeech, NormalizePartOfSpeech(raw))
}

type Card struct {
	model.Model

	ID                int64     `json:"id"`
	EnglishTerm       string    `json:"english_term" db:"english_term"`
	IndonesianMeaning string    `json:"indonesian_meaning" db:"indonesian_meaning"`
	Phonetic          *string   `json:"phonetic"`
	PartOfSpeech      string    `json:"part_of_speech" db:"part_of_speech,default"`
	Topic             *string   `json:"topic"`
	ExampleEn         *string   `json:"example_en" db:"example_en"`
	ExampleId         *string   `json:"example_id" db:"example_id"`
	ClozeSentence     *string   `json:"cloze_sentence" db:"cloze_sentence"`
	MnemonicHint      *string   `json:"mnemonic_hint" db:"mnemonic_hint"`
	Synonyms          *string   `json:"synonyms"`
	AudioURL          *string   `json:"audio_url" db:"audio_url"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	Progresses []UserCardProgress `json:"progresses,omitzero" model:"has_many"`
}
