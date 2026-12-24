// Package repo stores charts and teachers in Firestore. It is the only package that knows the
// database, and it decides nothing: the rules are in package usecase. What it has to do is defined
// by domain.Repo.
package repo

import (
	"context"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"seats/domain"
)

// Repo implements domain.Repo.
type Repo struct{ db *firestore.Client }

var _ domain.Repo = (*Repo)(nil)

// New returns a Repo that keeps everything in db.
func New(db *firestore.Client) *Repo { return &Repo{db} }

func (r *Repo) teacher(email string) *firestore.DocumentRef {
	return r.db.Collection("teachers").Doc(email)
}
func (r *Repo) chart(id string) *firestore.DocumentRef { return r.db.Collection("charts").Doc(id) }

type snapshot = firestore.DocumentSnapshot

// Each document keeps its name in the struct, but not a second time in the database.

func chartFrom(doc *snapshot) (domain.Chart, error) {
	return into(doc, domain.Chart{ID: doc.Ref.ID})
}

func teacherFrom(doc *snapshot) (domain.Teacher, error) {
	return into(doc, domain.Teacher{Email: doc.Ref.ID})
}

func into[T any](doc *snapshot, found T) (T, error) {
	err := doc.DataTo(&found)
	return found, err
}

// one reads a document that may not exist.
func one[T any](doc *snapshot, err error, from func(*snapshot) (T, error)) (*T, error) {
	if status.Code(err) == codes.NotFound {
		return nil, domain.ErrNotFound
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

func (r *Repo) Read(ctx context.Context) domain.Reader {
	return reader{r, func(ref *firestore.DocumentRef) (*snapshot, error) { return ref.Get(ctx) }}
}

func (r reader) Chart(id string) (*domain.Chart, error) {
	doc, err := r.get(r.chart(id))
	return one(doc, err, chartFrom)
}

func (r reader) Teacher(email string) (*domain.Teacher, error) {
	doc, err := r.get(r.teacher(email))
	return one(doc, err, teacherFrom)
}

func (r *Repo) ChartsOf(ctx context.Context, owner string) ([]domain.Chart, error) {
	return all(r.db.Collection("charts").Where("owner", "==", owner).
		Select("title", "updatedAt", "deletedAt", "deleteAt").Documents(ctx), chartFrom)
}

func (r *Repo) CreateChart(ctx context.Context, chart *domain.Chart) error {
	_, err := r.chart(chart.ID).Create(ctx, chart)
	return err
}

func (r *Repo) Teachers(ctx context.Context) ([]domain.Teacher, error) {
	return all(r.db.Collection("teachers").Documents(ctx), teacherFrom)
}

func (r *Repo) TeachersToDelete(ctx context.Context, now int64) ([]string, error) {
	return r.due(ctx, "teachers", "deleteAt", now)
}

func (r *Repo) ChartsToDelete(ctx context.Context, now int64) ([]string, error) {
	return r.due(ctx, "charts", "deleteAt", now)
}

func (r *Repo) due(ctx context.Context, collection, field string, now int64) ([]string, error) {
	return all(r.db.Collection(collection).Where(field, "<=", now).Select().Documents(ctx),
		func(doc *snapshot) (string, error) { return doc.Ref.ID, nil })
}
