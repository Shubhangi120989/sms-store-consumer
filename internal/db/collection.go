package db

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
)

// Collection is a minimal interface used by the application to interact with a
// storage collection. It is intentionally small to make testing easy.
type Collection interface {
	InsertOne(ctx context.Context, document interface{}) (interface{}, error)
	Find(ctx context.Context, filter interface{}) (Cursor, error)
}

// Cursor is a small wrapper over mongo.Cursor to support testing.
type Cursor interface {
	All(ctx context.Context, val interface{}) error
	Close(ctx context.Context) error
}

type mongoCollection struct {
	col *mongo.Collection
}

func (m *mongoCollection) InsertOne(ctx context.Context, document interface{}) (interface{}, error) {
	return m.col.InsertOne(ctx, document)
}

func (m *mongoCollection) Find(ctx context.Context, filter interface{}) (Cursor, error) {
	cur, err := m.col.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &mongoCursor{cur: cur}, nil
}

type mongoCursor struct {
	cur *mongo.Cursor
}

func (c *mongoCursor) All(ctx context.Context, val interface{}) error {
	return c.cur.All(ctx, val)
}

func (c *mongoCursor) Close(ctx context.Context) error {
	return c.cur.Close(ctx)
}
