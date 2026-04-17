package post

import (
	"context"
	"errors"
	"go-tweets/internal/model"
)

func (r *postRepository) UpdatePost(ctx context.Context, model *model.PostModel, postID int64) error {
	query := `
		update
			posts
		set
			title = ?, content = ?, updated_at = ?
		where
			id = ?
	`

	result, err := r.db.ExecContext(ctx, query, model.Title, model.Content, model.UpdatedAt, postID)
	if err != nil {
		return err
	}

	nowAffected, _ := result.RowsAffected()
	if nowAffected == 0 {
		return errors.New("nothing to update")
	}

	return nil
}
