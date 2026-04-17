package post

import (
	"context"
	"errors"
	"time"
)

func (r *postRepository) SoftDeletePost(ctx context.Context, postID int64, now time.Time) error {
	query := `
		update
			posts
		set
			deleted_at = ?
		where
			id = ?
	`

	result, err := r.db.ExecContext(ctx, query, now, postID)
	if err != nil {
		return err
	}

	nowAffected, _ := result.RowsAffected()
	if nowAffected == 0 {
		return errors.New("nothing to update data")
	}

	return nil
}
