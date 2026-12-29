package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"vasko.vkedu.hw3.back/internal/httpapi"
	"vasko.vkedu.hw3.back/internal/mongostore"
	"vasko.vkedu.hw3.back/internal/routes"
)

func TestMongoCatalog(t *testing.T) {
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("set MONGODB_TEST_URI to run MongoDB integration tests")
	}
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetTimeout(5 * time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	db := client.Database("routes_test_" + bson.NewObjectID().Hex())
	defer func() {
		if err := db.Drop(context.Background()); err != nil {
			t.Error(err)
		}
	}()
	ctx := t.Context()
	store := mongostore.New(db)
	catalog, err := routes.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Seed(ctx, catalog); err != nil {
		t.Fatal(err)
	}
	router := httpapi.NewRouter(store)
	for i := range catalog.Routes {
		catalog.Routes[i].ImageURL = "http://example.com" + catalog.Routes[i].ImageURL
	}
	check := func(path string, want any) {
		t.Helper()
		res := httptest.NewRecorder()
		router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		expected, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		if res.Code != http.StatusOK || !bytes.Equal(bytes.TrimSpace(res.Body.Bytes()), expected) {
			t.Fatalf("%s: unexpected response %d: %s", path, res.Code, res.Body)
		}
	}
	check("/api/v1/routes", catalog.Routes)
	check("/api/v1/filters", catalog.Filters)
	check("/api/v1/routes/city?city="+url.QueryEscape("МОСКВА"), catalog.Routes[:3])
	check("/api/v1/routes/search?"+url.Values{
		"name": {"ПРОГУЛ"}, "tag": {"история", "архитектура", "Пешком"},
	}.Encode(), catalog.Routes[:1])
	check("/api/v1/routes/search?name=.*", []routes.Route{})
	check("/api/v1/routes/search?tag=unknown", []routes.Route{})

	collection := db.Collection("routes")
	if _, err := collection.UpdateOne(ctx, bson.M{"_id": 1}, bson.M{"$set": bson.M{"name": "Edited"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := collection.DeleteOne(ctx, bson.M{"_id": 2}); err != nil {
		t.Fatal(err)
	}
	if err := mongostore.New(db).Seed(ctx, catalog); err != nil {
		t.Fatal(err)
	}
	catalog.Routes[0].Name = "Edited"
	check("/api/v1/routes", append(catalog.Routes[:1], catalog.Routes[2:]...))
}
