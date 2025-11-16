package postgres

import (
	"context"
	"errors"
	"fmt"
	"math/rand"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/m1ll3r1337/AvitoPRService/internal/model"
	"github.com/m1ll3r1337/AvitoPRService/internal/repository/sqlc/gen"
)

type PullRequestRepo struct {
	store *SQLStore
}

func NewPRRepository(store *SQLStore) *PullRequestRepo {
	return &PullRequestRepo{store: store}
}

func (r *PullRequestRepo) CreatePRWithAutoAssign(ctx context.Context, pr *model.PullRequest) (*model.PullRequest, error) {
	var createdPR *model.PullRequest

	err := r.store.execTx(ctx, func(q *gen.Queries) error {
		dbPR, err := q.CreatePR(ctx, gen.CreatePRParams{
			ID:       pr.ID,
			Name:     pr.Name,
			AuthorID: pr.AuthorID,
			Status:   string(pr.Status),
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == pgerrcode.UniqueViolation {
					return model.ErrPRExists
				}
			}
			return fmt.Errorf("create PR: %w", err)
		}

		author, err := q.GetUser(ctx, pr.AuthorID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return model.ErrUserNotFound
			}
			return fmt.Errorf("get author team: %w", err)
		}

		ids := []string{author.ID}
		candidates, err := q.GetActiveTeamMembers(ctx, gen.GetActiveTeamMembersParams{
			TeamName: author.TeamName,
			Ids:      ids,
		})

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return model.ErrTeamNotFound
			}
			return fmt.Errorf("find reviewer candidates: %w", err)
		}

		selectedIDs := r.selectRandomReviewers(candidates, 2)
		if len(selectedIDs) < 2 {
			err = q.SetNeedMoreReviewers(ctx, gen.SetNeedMoreReviewersParams{
				ID:                pr.ID,
				NeedMoreReviewers: true,
			})
			if err != nil {
				return fmt.Errorf("set needMoreReviewers: %w", err)
			}
		}
		for _, id := range selectedIDs {
			err := q.AssignReviewer(ctx, gen.AssignReviewerParams{
				PrID:   dbPR.ID,
				UserID: id,
			})
			if err != nil {
				return fmt.Errorf("assign reviewer %s: %w", id, err)
			}
		}

		createdPR = &model.PullRequest{
			ID:                dbPR.ID,
			Name:              dbPR.Name,
			AuthorID:          dbPR.AuthorID,
			Status:            model.PRStatus(dbPR.Status),
			AssignedReviewers: selectedIDs,
			CreatedAt:         dbPR.CreatedAt,
		}

		return nil
	})

	return createdPR, err
}

func (r *PullRequestRepo) selectRandomReviewers(candidates []gen.User, count int) []string {
	if len(candidates) == 0 {
		res := make([]string, 0)
		return res
	}

	shuffled := make([]gen.User, len(candidates))
	copy(shuffled, candidates)

	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	if count > len(shuffled) {
		count = len(shuffled)
	}
	var res []string
	for _, c := range shuffled[:count] {
		res = append(res, c.ID)
	}

	return res
}

func (r *PullRequestRepo) Merge(ctx context.Context, prID string, status string) (*model.PullRequest, error) {
	pr := model.PullRequest{}
	err := r.store.execTx(ctx, func(q *gen.Queries) error {
		_ = r.store.UpdatePRStatus(ctx, gen.UpdatePRStatusParams{
			ID:     prID,
			Status: status,
		})
		dbPr, err := r.store.GetPR(ctx, prID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return model.ErrPRNotFound
			}
			return fmt.Errorf("update PR status: %w", err)
		}

		prReviewers, err := r.store.GetPRReviewers(ctx, prID)
		if err != nil {
			return fmt.Errorf("get PR with reviewers: %w", err)
		}

		pr.ID = dbPr.ID
		pr.Name = dbPr.Name
		pr.AuthorID = dbPr.AuthorID
		pr.Status = model.PRStatus(dbPr.Status)
		pr.CreatedAt = dbPr.CreatedAt
		pr.MergedAt = dbPr.MergedAt.Time
		pr.AssignedReviewers = prReviewers

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("merge PR: %w", err)
	}

	return &pr, nil
}

func (r *PullRequestRepo) Reassign(ctx context.Context, prID string, oldReviewerID string) (*model.PullRequest, string, error) {
	var pr model.PullRequest
	replacement := ""
	err := r.store.execTx(ctx, func(q *gen.Queries) error {
		dbPR, err := r.store.GetPR(ctx, prID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return model.ErrPRNotFound
			}

			return fmt.Errorf("get PR: %w", err)
		}
		if dbPR.Status == string(model.PRStatusMerged) {
			return model.ErrPRMerged
		}

		oldReviewer, err := q.GetUser(ctx, oldReviewerID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return model.ErrUserNotFound
			}
			return fmt.Errorf("get old reviewer: %w", err)
		}

		oldReviewers, err := q.GetPRReviewers(ctx, prID)
		exclude := make(map[string]bool)
		for _, rev := range oldReviewers {
			exclude[rev] = true
		}

		if !exclude[oldReviewerID] {
			return model.ErrNotAssigned
		}

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return model.ErrPRNotFound
			}
			return fmt.Errorf("get old reviewers: %w", err)
		}

		candidates, err := q.GetActiveTeamMembers(ctx, gen.GetActiveTeamMembersParams{
			TeamName: oldReviewer.TeamName,
			Ids:      oldReviewers,
		})

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return model.ErrNoCandidates
			}
			return fmt.Errorf("find reviewer candidates: %w", err)
		}

		newReviewer := r.selectRandomReviewers(candidates, 1)
		err = q.AssignReviewer(ctx, gen.AssignReviewerParams{
			PrID:   prID,
			UserID: newReviewer[0],
		})
		if err != nil {
			return fmt.Errorf("assign reviewer %s: %w", newReviewer[0], err)
		}

		err = q.DeleteAssignment(ctx, gen.DeleteAssignmentParams{
			PrID:   prID,
			UserID: oldReviewers[0],
		})
		if err != nil {
			return fmt.Errorf("delete assignment: %w", err)
		}

		newReviewers, err := q.GetPRReviewers(ctx, prID)
		if err != nil {
			return fmt.Errorf("get PR reviewers: %w", err)
		}

		replacement = newReviewers[0]
		pr = model.PullRequest{
			ID:                dbPR.ID,
			Name:              dbPR.Name,
			AuthorID:          dbPR.AuthorID,
			Status:            model.PRStatus(dbPR.Status),
			AssignedReviewers: newReviewers,
			CreatedAt:         dbPR.CreatedAt,
		}

		return nil
	})

	if err != nil {
		return nil, "", fmt.Errorf("reassign PR: %w", err)
	}

	return &pr, replacement, nil
}
