package models

import (
	"slices"
	"strings"
)

type TopicInfo struct {
	ID              string `json:"id"`
	Section         string `json:"section"`
	SectionTitle    string `json:"section_title"`
	Title           string `json:"title"`
	Subtitle        string `json:"subtitle"`
	PartOfSpeechKey string `json:"part_of_speech_key,omitempty"`
}

var AllTopics = []TopicInfo{
	// Basic Vocabulary (13 topics)
	{ID: "fruits", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Nama Buah", Subtitle: "Fruit names"},
	{ID: "animals", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Nama Hewan", Subtitle: "Animal names"},
	{ID: "colors", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Warna", Subtitle: "Colors"},
	{ID: "numbers", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Angka", Subtitle: "Numbers"},
	{ID: "food", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Makanan", Subtitle: "Food"},
	{ID: "drinks", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Minuman", Subtitle: "Drinks"},
	{ID: "vegetables", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Sayuran", Subtitle: "Vegetables"},
	{ID: "clothing", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Pakaian", Subtitle: "Clothing"},
	{ID: "family", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Keluarga", Subtitle: "Family members"},
	{ID: "school", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Sekolah", Subtitle: "School items"},
	{ID: "transportation", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Transportasi", Subtitle: "Transportation"},
	{ID: "furniture", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Perabotan Rumah", Subtitle: "Furniture"},
	{ID: "house_parts", Section: "basic", SectionTitle: "BASIC VOCABULARY", Title: "Bagian Rumah", Subtitle: "Parts of house"},

	// Daily Vocabulary (13 topics)
	{ID: "buildings", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Bangunan", Subtitle: "Buildings"},
	{ID: "utensils", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Alat Masak", Subtitle: "Cooking utensils"},
	{ID: "cooking", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Masakan", Subtitle: "Cooking"},
	{ID: "taste", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Rasa", Subtitle: "Taste"},
	{ID: "weather", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Cuaca", Subtitle: "Weather"},
	{ID: "body_parts", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Bagian Tubuh", Subtitle: "Body parts"},
	{ID: "occupations", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Pekerjaan", Subtitle: "Occupations"},
	{ID: "daily_activities", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Aktivitas Harian", Subtitle: "Daily activities"},
	{ID: "household_chores", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Pekerjaan Rumah", Subtitle: "Household chores"},
	{ID: "market", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Pasar", Subtitle: "Market"},
	{ID: "shopping_money", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Belanja & Uang", Subtitle: "Shopping and money"},
	{ID: "health", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Kesehatan", Subtitle: "Health"},
	{ID: "body_movements", Section: "daily", SectionTitle: "DAILY VOCABULARY", Title: "Gerakan Tubuh", Subtitle: "Body movements"},

	// Advanced Vocabulary (17 topics)
	{ID: "personality", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Kepribadian", Subtitle: "Personality"},
	{ID: "appearance", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Penampilan Fisik", Subtitle: "Physical appearance"},
	{ID: "shapes", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Bentuk", Subtitle: "Shapes"},
	{ID: "suffix_less", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Akhiran -less", Subtitle: "Word formation"},
	{ID: "suffix_ly", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Akhiran -ly", Subtitle: "Adverb formation"},
	{ID: "public_signs", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Tanda RS & Kantor", Subtitle: "Public signs"},
	{ID: "taxi", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Taksi & Perjalanan", Subtitle: "Transportation service"},
	{ID: "restaurant", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Restoran", Subtitle: "Restaurant"},
	{ID: "airplane", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Pesawat Terbang", Subtitle: "Airplane"},
	{ID: "airport_signs", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Tanda Bandara", Subtitle: "Airport signs"},
	{ID: "office", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Kantor", Subtitle: "Office"},
	{ID: "social_media", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Media Sosial", Subtitle: "Social media"},
	{ID: "slang", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Bahasa Gaul", Subtitle: "Slang"},
	{ID: "warning_signs", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Tanda Peringatan", Subtitle: "Warning signs"},
	{ID: "country", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Negara", Subtitle: "Country"},
	{ID: "agriculture", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Pertanian", Subtitle: "Agriculture"},
	{ID: "politics", Section: "advanced", SectionTitle: "ADVANCED VOCABULARY", Title: "Politik", Subtitle: "Politics"},

	// Grammar Vocabulary (8 topics: 4 backed by part_of_speech, 4 backed by topic)
	{ID: "grammar_noun", Section: "grammar", SectionTitle: "GRAMMAR VOCABULARY", Title: "Kata Benda", Subtitle: "Noun", PartOfSpeechKey: PosNoun},
	{ID: "grammar_pronoun", Section: "grammar", SectionTitle: "GRAMMAR VOCABULARY", Title: "Kata Ganti", Subtitle: "Pronoun"},
	{ID: "grammar_verb", Section: "grammar", SectionTitle: "GRAMMAR VOCABULARY", Title: "Kata Kerja", Subtitle: "Verb", PartOfSpeechKey: PosVerb},
	{ID: "grammar_preposition", Section: "grammar", SectionTitle: "GRAMMAR VOCABULARY", Title: "Kata Depan", Subtitle: "Preposition"},
	{ID: "grammar_conjunction", Section: "grammar", SectionTitle: "GRAMMAR VOCABULARY", Title: "Kata Hubung", Subtitle: "Conjunction"},
	{ID: "grammar_adverb", Section: "grammar", SectionTitle: "GRAMMAR VOCABULARY", Title: "Kata Keterangan", Subtitle: "Adverb", PartOfSpeechKey: PosAdverb},
	{ID: "grammar_interjection", Section: "grammar", SectionTitle: "GRAMMAR VOCABULARY", Title: "Kata Seru", Subtitle: "Interjection"},
	{ID: "grammar_adjective", Section: "grammar", SectionTitle: "GRAMMAR VOCABULARY", Title: "Kata Sifat", Subtitle: "Adjective", PartOfSpeechKey: PosAdjective},
}

func ThematicTopics() []TopicInfo {
	out := make([]TopicInfo, 0, len(AllTopics))
	for _, topic := range AllTopics {
		if topic.PartOfSpeechKey == "" {
			out = append(out, topic)
		}
	}
	return out
}

func ValidThematicTopicIDs() []string {
	topics := ThematicTopics()
	ids := make([]string, 0, len(topics))
	for _, topic := range topics {
		ids = append(ids, topic.ID)
	}
	return ids
}

func NormalizeTopic(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func IsValidThematicTopic(raw string) bool {
	if raw == "" {
		return false
	}
	return slices.Contains(ValidThematicTopicIDs(), NormalizeTopic(raw))
}
