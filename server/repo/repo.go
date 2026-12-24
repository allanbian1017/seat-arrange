// Package repo stores charts, rounds and teachers in Firestore. It is the only package that knows the
// database, and it decides nothing: the rules are in package usecase.
package repo

import (
	"context"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"seats/model"
	"seats/turns"
	"seats/usecase"
)

type Repo struct{ db *firestore.Client }

func New(db *firestore.Client) *Repo { return &Repo{db} }

func (r *Repo) teacher(email string) *firestore.DocumentRef {
	return r.db.Collection("teachers").Doc(email)
}
func (r *Repo) chart(id string) *firestore.DocumentRef   { return r.db.Collection("charts").Doc(id) }
func (r *Repo) round(link string) *firestore.DocumentRef { return r.db.Collection("rounds").Doc(link) }
func (r *Repo) heartbeat() *firestore.DocumentRef        { return r.db.Collection("system").Doc("heartbeat") }

type snapshot = firestore.DocumentSnapshot

// Each document keeps its name in the struct, but not a second time in the database.

func chartFrom(doc *snapshot) (model.Chart, error) { return into(doc, model.Chart{ID: doc.Ref.ID}) }
func roundFrom(doc *snapshot) (model.Round, error) { return into(doc, model.Round{Link: doc.Ref.ID}) }
func teacherFrom(doc *snapshot) (model.Teacher, error) {
	return into(doc, model.Teacher{Email: doc.Ref.ID})
}

func into[T any](doc *snapshot, found T) (T, error) {
	err := doc.DataTo(&found)
	return found, err
}

// one reads a document that may not exist.
func one[T any](doc *snapshot, err error, from func(*snapshot) (T, error)) (*T, error) {
	if status.Code(err) == codes.NotFound {
		return nil, usecase.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	found, err := from(doc)
	return &found, err
}

func all[T any](docs *firestore.DocumentIterator, from func(*snapshot) (T, error)) ([]T, error) {
	found, err := docs.GetAll()
	if err != nil {
		return nil, err
	}
	list := make([]T, len(found))
	for i, doc := range found {
		if list[i], err = from(doc); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// reader reads documents one by one, or inside a transaction.
type reader struct {
	*Repo
	get func(*firestore.DocumentRef) (*snapshot, error)
}

func (r *Repo) Read(ctx context.Context) usecase.Reader {
	return reader{r, func(ref *firestore.DocumentRef) (*snapshot, error) { return ref.Get(ctx) }}
}

func (r reader) Chart(id string) (*model.Chart, error) {
	doc, err := r.get(r.chart(id))
	return one(doc, err, chartFrom)
}

func (r reader) Round(link string) (*model.Round, error) {
	doc, err := r.get(r.round(link))
	return one(doc, err, roundFrom)
}

func (r reader) Teacher(email string) (*model.Teacher, error) {
	doc, err := r.get(r.teacher(email))
	return one(doc, err, teacherFrom)
}

func (r *Repo) ChartsOf(ctx context.Context, owner string) ([]model.Chart, error) {
	return all(r.db.Collection("charts").Where("owner", "==", owner).
		Select("title", "updatedAt", "deletedAt", "deleteAt").Documents(ctx), chartFrom)
}

func (r *Repo) CreateChart(ctx context.Context, chart *model.Chart) error {
	_, err := r.chart(chart.ID).Create(ctx, chart)
	return err
}

func (r *Repo) Teachers(ctx context.Context) ([]model.Teacher, error) {
	return all(r.db.Collection("teachers").Documents(ctx), teacherFrom)
}

func (r *Repo) RunningRounds(ctx context.Context) ([]model.Round, error) {
	return all(r.db.Collection("rounds").Where("status", "==", turns.Running).Documents(ctx), roundFrom)
}

func (r *Repo) TeachersToDelete(ctx context.Context, now int64) ([]string, error) {
	return r.due(ctx, "teachers", "deleteAt", now)
}

func (r *Repo) ChartsToDelete(ctx context.Context, now int64) ([]string, error) {
	return r.due(ctx, "charts", "deleteAt", now)
}

func (r *Repo) RoundsToDelete(ctx context.Context, now int64) ([]string, error) {
	return r.due(ctx, "rounds", "deleteAt", now)
}

func (r *Repo) CodesToDelete(ctx context.Context, now int64) ([]string, error) {
	return r.due(ctx, "rounds", "codesDeleteAt", now)
}

func (r *Repo) due(ctx context.Context, collection, field string, now int64) ([]string, error) {
	return all(r.db.Collection(collection).Where(field, "<=", now).Select().Documents(ctx),
		func(doc *snapshot) (string, error) { return doc.Ref.ID, nil })
}

type beat struct {
	At int64 `firestore:"at"`
}

func (r *Repo) Heartbeat(ctx context.Context) (int64, error) {
	doc, err := r.heartbeat().Get(ctx)
	last, err := one(doc, err, func(doc *snapshot) (beat, error) { return into(doc, beat{}) })
	if err != nil {
		return 0, err
	}
	return last.At, nil
}

func (r *Repo) SaveHeartbeat(ctx context.Context, at int64) error {
	_, err := r.heartbeat().Set(ctx, beat{at})
	return err
}
