package feature_test

import (
	"strconv"
	"testing"

	"app/handlers/posts"
	"app/models"
	"app/tests"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
)

func TestAPIRequiresBearerTokenAndReturnsLaravelPagination(t *testing.T) {
	client := tests.New(t, laraveltest.SeedOnce("database", "demo"))
	client.GetJSON("/api/posts").AssertUnauthorized()

	token := "go-test-token-that-is-only-used-in-this-process"
	digest := posts.DigestToken(token)
	user := models.User{Name: "API test", Email: "api@example.test", Password: "unused", APIToken: &digest}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	response := client.WithHeader("Authorization", "Bearer "+token).GetJSON("/api/posts").AssertOK()
	response.AssertJSONCount("data", 10)
	response.AssertJSONPath("meta.current_page", 1)
	response.AssertJSONPath("meta.total", 60)
	response.AssertJSONPath("links.next", "http://example.com/api/posts?page=2")
	response.AssertJSONPath("meta.links.1.label", "1")
	response.AssertJSONPath("meta.links.1.active", true)
	response.AssertJSONPath("data.0.is_featured", 0)
}

func TestAPIValidationRejectsInvalidCreate(t *testing.T) {
	client := tests.New(t, laraveltest.SeedOnce("database"))
	token := "go-test-validation-token"
	digest := posts.DigestToken(token)
	user := models.User{Name: "API validation", Email: "api-validation@example.test", Password: "unused", APIToken: &digest}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.WithHeader("Authorization", "Bearer "+token).
		PostJSON("/api/posts", map[string]any{"title": "Incomplete post"}).
		AssertUnprocessable()
}

func TestAPIDeleteReturnsNoContentAndSoftDeletes(t *testing.T) {
	client := tests.New(t, laraveltest.SeedOnce("database"))
	token := "go-test-delete-token"
	digest := posts.DigestToken(token)
	user := models.User{Name: "API delete", Email: "api-delete@example.test", Password: "unused", APIToken: &digest}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	post := models.Post{Title: "Delete me", Slug: "delete-me-api-test", Description: "test", Content: "<p>test</p>", CategoryID: 1}
	if err := model.Create(client.Context(), &post); err != nil {
		t.Fatal(err)
	}

	client.WithHeader("Authorization", "Bearer "+token).Delete("/api/posts/" + strconv.FormatInt(post.ID, 10)).AssertNoContent()
	if exists, err := models.QueryPost().WhereEq("id", post.ID).Exists(client.Context()); err != nil || exists {
		t.Fatalf("soft-deleted post exists=%v, err=%v", exists, err)
	}
}
