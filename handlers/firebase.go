package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"

	"github.com/BreadBrand/breadmachine/models"
)

var client *firestore.Client
var authClient *auth.Client
var allowedUIDs map[string]struct{}

func parseAllowedUIDs(raw string) (map[string]struct{}, error) {
	uids := make(map[string]struct{})
	for _, part := range strings.Split(raw, ",") {
		if uid := strings.TrimSpace(part); uid != "" {
			uids[uid] = struct{}{}
		}
	}
	if len(uids) == 0 {
		return nil, errors.New("OWNER_UIDS must list at least one Firebase UID")
	}
	return uids, nil
}

func isAllowedUID(uid string) bool {
	_, ok := allowedUIDs[uid]
	return ok
}

// InitFirebase initializes the Firebase Firestore client
func InitFirebase() error {
	uids, err := parseAllowedUIDs(os.Getenv("OWNER_UIDS"))
	if err != nil {
		return err
	}
	allowedUIDs = uids

	opt := option.WithCredentialsFile("/etc/breadmachine/serviceAccountKey.json")
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		return err
	}

	authClient, err = app.Auth(context.Background())
	if err != nil {
		return err
	}

	client, err = app.Firestore(context.Background())
	if err != nil {
		return err
	}

	log.Println("Firebase initialized successfully")
	return nil
}

// authenticate verifies the Firebase ID token in the request's Authorization
// header (format "Bearer <token>") and returns the caller's UID. ok is false
// if the header is missing, malformed, or the token fails verification —
// callers decide how to report that themselves, since each protected route
// currently returns a different error shape (see CreateRecipe vs. ParseHandler).
func authenticate(r *http.Request) (uid string, ok bool) {
	tokenString := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	token, err := authClient.VerifyIDToken(r.Context(), tokenString)
	if err != nil || !isAllowedUID(token.UID) {
		return "", false
	}
	return token.UID, true
}

// FetchAllRecipesFromFirebase retrieves all recipes from Firestore
func FetchAllRecipesFromFirebase(ctx context.Context) ([]models.Recipe, error) {
	docs, err := client.Collection("Recipes").Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	recipes := make([]models.Recipe, 0, len(docs))
	for _, doc := range docs {
		var recipe models.Recipe
		if err := doc.DataTo(&recipe); err != nil {
			return nil, err
		}
		recipe.ID = doc.Ref.ID
		recipes = append(recipes, recipe)
	}
	return recipes, nil
}
