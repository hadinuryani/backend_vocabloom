package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminRoutesRequireAuthenticatedAdmin(t *testing.T) {
	client := tests.New(t)

	// Guest is redirected to /login
	client.Get("/admin").AssertRedirect("/login")
	client.Get("/admin/cards").AssertRedirect("/login")

	// Signed-in non-admin learner receives 403 Forbidden
	learner := tests.Create(t, client, factories.User)
	client.ActingAs(&learner).Get("/admin").AssertStatus(403)
	client.ActingAs(&learner).Get("/admin/users").AssertStatus(403)
}

func TestAdminCanLoginAndManageCardsAndUsers(t *testing.T) {
	client := tests.New(t)

	hashedPw, err := hash.Make(client.Context(), "secret123")
	if err != nil {
		t.Fatal(err)
	}

	adminUser := tests.Create(t, client, factories.User.State(factories.Admin), func(u *models.User) {
		u.Email = "admin-test@vocabloom.app"
		u.Password = hashedPw
	})
	learner := tests.Create(t, client, factories.User, func(u *models.User) {
		u.Email = "learner-test@vocabloom.app"
		u.Password = hashedPw
	})

	// Non-admin cannot sign into Web Admin
	client.From("/login").
		Post("/login", url.Values{
			"email":    {learner.Email},
			"password": {"secret123"},
		}).
		AssertRedirectBackWithErrors("email")

	// Admin logs in successfully and lands on Dashboard
	client.Post("/login", url.Values{
		"email":    {adminUser.Email},
		"password": {"secret123"},
	}).AssertRedirect("/admin")

	// Dashboard renders Inertia page with stats (no Deck stats)
	client.ActingAs(&adminUser).
		Get("/admin").
		AssertOK().
		AssertInertia("Admin/Dashboard").
		AssertProp("stats.users_count", 2).
		AssertProp("stats.pos_count", 5)

	// Admin creates a Card directly without requiring any Deck
	client.ActingAs(&adminUser).
		From("/admin/cards").
		PostJSON("/admin/cards", map[string]any{
			"english_term":       "persevere",
			"indonesian_meaning": "tekun bertahan, pantang menyerah",
			"phonetic":           "/ˌpɜːrsəˈvɪr/",
			"part_of_speech":     "Verb",
			"topic":              "Personality",
		}).
		AssertRedirect("/admin/cards")

	createdCard, err := model.Query[models.Card]().
		WhereEq("english_term", "persevere").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if createdCard.PartOfSpeech != models.PosVerb {
		t.Fatalf("expected normalized part_of_speech 'verb', got %q", createdCard.PartOfSpeech)
	}
	if createdCard.Topic == nil || *createdCard.Topic != "personality" {
		t.Fatalf("expected normalized topic 'personality', got %v", createdCard.Topic)
	}

	// Admin cannot create a duplicate card differing only by case
	client.ActingAs(&adminUser).
		From("/admin/cards").
		PostJSON("/admin/cards", map[string]any{
			"english_term":       "PERSEVERE",
			"indonesian_meaning": "duplikat huruf besar",
			"part_of_speech":     "verb",
		}).
		AssertUnprocessable().
		AssertInvalid("english_term")

	// Admin Cards page renders the created card and filters by part_of_speech and topic
	client.ActingAs(&adminUser).
		Get("/admin/cards?part_of_speech=verb&topic=personality").
		AssertOK().
		AssertInertia("Admin/Cards/Index").
		AssertProp("cards.total", 1).
		AssertProp("cards.data.0.english_term", "persevere").
		AssertProp("filters.topic", "personality")

	// Admin updates the card (including clearing topic to null)
	client.ActingAs(&adminUser).
		From("/admin/cards").
		PatchJSON(fmt.Sprintf("/admin/cards/%d", createdCard.ID), map[string]any{
			"indonesian_meaning": "pantang menyerah dalam belajar",
			"topic":              nil,
		}).
		AssertRedirect("/admin/cards")

	client.AssertDatabaseHas("cards", db.Values{
		"id":                 createdCard.ID,
		"indonesian_meaning": "pantang menyerah dalam belajar",
		"topic":              nil,
	})

	// Admin assigns and clears topic with empty string (as Inertia select submits)
	client.ActingAs(&adminUser).
		From("/admin/cards").
		PatchJSON(fmt.Sprintf("/admin/cards/%d", createdCard.ID), map[string]any{
			"topic": "daily_activities",
		}).
		AssertRedirect("/admin/cards")

	client.ActingAs(&adminUser).
		From("/admin/cards").
		PatchJSON(fmt.Sprintf("/admin/cards/%d", createdCard.ID), map[string]any{
			"topic": "",
		}).
		AssertRedirect("/admin/cards")

	client.AssertDatabaseHas("cards", db.Values{
		"id":    createdCard.ID,
		"topic": nil,
	})

	// Admin Users page & guard against revoking own admin status
	client.ActingAs(&adminUser).
		Get("/admin/users").
		AssertOK().
		AssertInertia("Admin/Users/Index").
		AssertProp("users.total", 2)

	client.ActingAs(&adminUser).
		From("/admin/users").
		PatchJSON(fmt.Sprintf("/admin/users/%d", adminUser.ID), map[string]any{
			"is_admin": false,
		}).
		AssertStatus(422).
		AssertInvalid("is_admin")

	// Admin promotes learner to admin
	client.ActingAs(&adminUser).
		From("/admin/users").
		PatchJSON(fmt.Sprintf("/admin/users/%d", learner.ID), map[string]any{
			"is_admin": true,
		}).
		AssertRedirect("/admin/users")

	client.AssertDatabaseHas("users", db.Values{
		"id":       learner.ID,
		"is_admin": true,
	})

	// Admin deletes the card
	client.ActingAs(&adminUser).
		From("/admin/cards").
		Delete(fmt.Sprintf("/admin/cards/%d", createdCard.ID)).
		AssertRedirect("/admin/cards")

	client.AssertModelMissing(&createdCard)
}
