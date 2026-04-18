package comment

import (
	"context"
	"go-tweets/internal/model"
)

func (r *commentRepository) StoreLikeComment(ctx context.Context, model *model.CommentLikeModel) error {
	query := `
		insert into
			comment_likes (comment_id, user_id, created_at, updated_at)
		values
			(?, ?, ?, ?)
	`

	_, err := r.db.ExecContext(ctx, query, model.CommentID, model.UserID, model.CreatedAt, model.UpdatedAt)

	return err
}
