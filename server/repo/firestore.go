package repo

import (
	"context"
	"slices"

	"cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"seats/domain"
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

type snapshot = firestore.DocumentSnapshot

// The …Model types say how each document looks. The types in domain know nothing about that, so
// these turn one into the other. See docs/adr/0034-stored-models-in-repo.md.

// chartFrom also says when the chart was last changed, which Firestore knows of every document.
func chartFrom(doc *snapshot) (domain.Chart, error) {
	chart, err := from(doc, (*chartModel).chart)
	chart.UpdatedAt = doc.UpdateTime.Unix()
	return chart, err
}

func roundFrom(doc *snapshot) (domain.Round, error) { return from(doc, (*roundModel).round) }

func teacherFrom(doc *snapshot) (domain.Teacher, error) {
	return from(doc, (*teacherModel).teacher)
}

// from reads a document into its model, and turns that into the type in domain. A document's name
// is part of the second, but is not stored a second time.
func from[M, T any](doc *snapshot, convert func(m *M, name string) (T, error)) (T, error) {
	var m M
	if err := doc.DataTo(&m); err != nil {
		var none T
		return none, err
	}
	return convert(&m, doc.Ref.ID)
}

// each converts a list. A list that is missing stays missing.
func each[A, B any](list []A, convert func(A) B) []B {
	if list == nil {
		return nil
	}
	converted := make([]B, len(list))
	for i, item := range list {
		converted[i] = convert(item)
	}
	return converted
}

// one reads a document that may not exist.
func one[T any](doc *snapshot, err error, read func(*snapshot) (T, error)) (*T, error) {
	if status.Code(err) == codes.NotFound {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	found, err := read(doc)
	return &found, err
}

func all[T any](docs *firestore.DocumentIterator, read func(*snapshot) (T, error)) ([]T, error) {
	found, err := docs.GetAll()
	if err != nil {
		return nil, err
	}
	return readAll(found, read)
}

func readAll[T any](docs []*snapshot, read func(*snapshot) (T, error)) ([]T, error) {
	list := make([]T, len(docs))
	for i, doc := range docs {
		var err error
		if list[i], err = read(doc); err != nil {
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
	docs, err := r.db.Collection("charts").Where("owner", "==", owner).
		Select("title", "deletedAt").Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}
	// UpdatedAt has whole seconds only, which is too little to tell two quick changes apart.
	slices.SortFunc(docs, func(a, b *snapshot) int { return b.UpdateTime.Compare(a.UpdateTime) })
	return readAll(docs, chartFrom)
}

func (r *Firestore) CreateChart(ctx context.Context, chart *domain.Chart) error {
	chart.Revision = 1
	_, err := r.chart(chart.ID).Create(ctx, newChartModel(chart))
	return err
}

func (r *Firestore) Teachers(ctx context.Context) ([]domain.Teacher, error) {
	return all(r.db.Collection("teachers").Documents(ctx), teacherFrom)
}
