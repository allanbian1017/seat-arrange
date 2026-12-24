package repo

import (
	"context"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"seats/domain"
	"seats/domain/turns"
)

// Firestore implements Repo.
type Firestore struct{ db *firestore.Client }

var _ Repo = (*Firestore)(nil)

// New returns a Repo that keeps everything in db.
func New(db *firestore.Client) *Firestore { return &Firestore{db} }

func (r *Firestore) teacher(email string) *firestore.DocumentRef {
	return r.db.Collection("teachers").Doc(email)
}

func (r *Firestore) chart(id string) *firestore.DocumentRef {
	return r.db.Collection("charts").Doc(id)
}

func (r *Firestore) round(link string) *firestore.DocumentRef {
	return r.db.Collection("rounds").Doc(link)
}

func (r *Firestore) heartbeat() *firestore.DocumentRef {
	return r.db.Collection("system").Doc("heartbeat")
}

type snapshot = firestore.DocumentSnapshot

// Each document keeps its name in the struct, but not a second time in the database.

func chartFrom(doc *snapshot) (domain.Chart, error) {
	return into(doc, domain.Chart{ID: doc.Ref.ID})
}

func roundFrom(doc *snapshot) (domain.Round, error) {
	return into(doc, domain.Round{Link: doc.Ref.ID})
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
	*Firestore

	get func(*firestore.DocumentRef) (*snapshot, error)
}

func (r *Firestore) Read(ctx context.Context) Reader {
	return reader{r, func(ref *firestore.DocumentRef) (*snapshot, error) { return ref.Get(ctx) }}
}

func (r reader) Chart(id string) (*domain.Chart, error) {
	doc, err := r.get(r.chart(id))
	return one(doc, err, chartFrom)
}

func (r reader) Round(link string) (*domain.Round, error) {
	doc, err := r.get(r.round(link))
	return one(doc, err, roundFrom)
}

func (r reader) Teacher(email string) (*domain.Teacher, error) {
	doc, err := r.get(r.teacher(email))
	return one(doc, err, teacherFrom)
}

func (r *Firestore) ChartsOf(ctx context.Context, owner string) ([]domain.Chart, error) {
	return all(r.db.Collection("charts").Where("owner", "==", owner).
		Select("title", "updatedAt", "deletedAt", "deleteAt").Documents(ctx), chartFrom)
}

func (r *Firestore) CreateChart(ctx context.Context, chart *domain.Chart) error {
	_, err := r.chart(chart.ID).Create(ctx, chart)
	return err
}

func (r *Firestore) Teachers(ctx context.Context) ([]domain.Teacher, error) {
	return all(r.db.Collection("teachers").Documents(ctx), teacherFrom)
}

func (r *Firestore) RunningRounds(ctx context.Context) ([]domain.Round, error) {
	running := r.db.Collection("rounds").Where("status", "==", turns.Running)
	return all(running.Documents(ctx), roundFrom)
}

func (r *Firestore) TeachersToDelete(ctx context.Context, now int64) ([]string, error) {
	return r.due(ctx, "teachers", "deleteAt", now)
}

func (r *Firestore) ChartsToDelete(ctx context.Context, now int64) ([]string, error) {
	return r.due(ctx, "charts", "deleteAt", now)
}

func (r *Firestore) RoundsToDelete(ctx context.Context, now int64) ([]string, error) {
	return r.due(ctx, "rounds", "deleteAt", now)
}

func (r *Firestore) CodesToDelete(ctx context.Context, now int64) ([]string, error) {
	return r.due(ctx, "rounds", "codesDeleteAt", now)
}

func (r *Firestore) due(
	ctx context.Context, collection, field string, now int64,
) ([]string, error) {
	return all(r.db.Collection(collection).Where(field, "<=", now).Select().Documents(ctx),
		func(doc *snapshot) (string, error) { return doc.Ref.ID, nil })
}

type beat struct {
	At int64 `firestore:"at"`
}

func (r *Firestore) Heartbeat(ctx context.Context) (int64, error) {
	doc, err := r.heartbeat().Get(ctx)
	last, err := one(doc, err, func(doc *snapshot) (beat, error) { return into(doc, beat{}) })
	if err != nil {
		return 0, err
	}
	return last.At, nil
}

func (r *Firestore) SaveHeartbeat(ctx context.Context, at int64) error {
	_, err := r.heartbeat().Set(ctx, beat{At: at})
	return err
}
