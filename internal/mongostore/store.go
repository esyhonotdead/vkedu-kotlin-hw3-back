package mongostore

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"vasko.vkedu.hw3.back/internal/routes"
)

type Store struct {
	db *mongo.Database
}

func New(db *mongo.Database) *Store {
	return &Store{db: db}
}

func (s *Store) Seed(ctx context.Context, catalog routes.Catalog) error {
	state := s.db.Collection("seeds")
	key := bson.M{"_id": "demo-v1"}
	switch err := state.FindOne(ctx, key).Err(); err {
	case nil:
		return nil
	case mongo.ErrNoDocuments:
	default:
		return err
	}

	insert := func(collection string, id int, document any) error {
		_, err := s.db.Collection(collection).UpdateOne(ctx, bson.M{"_id": id},
			bson.M{"$setOnInsert": document}, options.UpdateOne().SetUpsert(true))
		if err != nil {
			return fmt.Errorf("seed %s %d: %w", collection, id, err)
		}
		return nil
	}
	for _, tag := range catalog.Filters {
		if err := insert("filters", tag.ID, tag); err != nil {
			return err
		}
	}
	for _, route := range catalog.Routes {
		if err := insert("routes", route.ID, route); err != nil {
			return err
		}
	}
	_, err := state.UpdateOne(ctx, key, bson.M{"$set": bson.M{"complete": true}}, options.UpdateOne().SetUpsert(true))
	return err
}

func find[T any](ctx context.Context, collection *mongo.Collection, query bson.M) ([]T, error) {
	cur, err := collection.Find(ctx, query, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	items := make([]T, 0)
	if err := cur.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) ListFilters(ctx context.Context) ([]routes.Tag, error) {
	return find[routes.Tag](ctx, s.db.Collection("filters"), bson.M{})
}

func (s *Store) FindRoutes(ctx context.Context, filter routes.Filter) ([]routes.Route, error) {
	query := bson.M{}
	if filter.City != "" {
		query["city"] = bson.Regex{Pattern: "\\A" + regexp.QuoteMeta(filter.City) + "\\z", Options: "i"}
	}
	if filter.Name != "" {
		query["name"] = bson.Regex{Pattern: regexp.QuoteMeta(filter.Name), Options: "i"}
	}
	if len(filter.Tags) > 0 {
		tags, err := s.ListFilters(ctx)
		if err != nil {
			return nil, err
		}
		var categories []int
		for _, name := range filter.Tags {
			found := false
			for _, tag := range tags {
				if !strings.EqualFold(tag.Name, name) {
					continue
				}
				found = true
				if tag.Type == "transport" {
					if id, ok := query["transportTypeId"]; ok && id != tag.ID {
						return []routes.Route{}, nil
					}
					query["transportTypeId"] = tag.ID
				} else {
					categories = append(categories, tag.ID)
				}
				break
			}
			if !found {
				return []routes.Route{}, nil
			}
		}
		if len(categories) > 0 {
			query["categoryIds"] = bson.M{"$all": categories}
		}
	}
	return find[routes.Route](ctx, s.db.Collection("routes"), query)
}
