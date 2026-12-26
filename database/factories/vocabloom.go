package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Card = factory.New(func(fake *factory.Faker) models.Card {
	phonetic := "/rɪˈzɪliənt/"
	return models.Card{
		EnglishTerm:       "resilient",
		IndonesianMeaning: "tangguh, cepat pulih",
		Phonetic:          &phonetic,
		PartOfSpeech:      models.PosAdjective,
	}
})
