package domain

import "context"

// KeepDeleted is how long whatever was deleted can be restored, in seconds.
const KeepDeleted = 30 * Day

// CleaningUsecase deletes for good whatever has waited its 30 days.
type CleaningUsecase interface {
	Clean(ctx context.Context, now int64) error
}
