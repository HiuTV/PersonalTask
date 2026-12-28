package postgres

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/HiuTV/PersonalTask/backend/internal/task"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	Pool    *pgxpool.Pool
	Owner   string
	Timeout time.Duration
}

func dbError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return task.Missing
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		slog.Error("postgres operation failed", "sqlstate", pg.Code)
		switch pg.Code[:2] {
		case "08", "40", "53", "55", "57":
			return task.Unavailable
		default:
			return err
		}
	}
	slog.Error("database operation failed", "timeout", errors.Is(err, context.DeadlineExceeded))
	return task.Unavailable
}

const columns = "id,title,description,status,priority,due_at,tags,parent_id,created_at,updated_at,deleted_at"
const selectOne = "SELECT " + columns + " FROM task.tasks WHERE owner_id=$1 AND id=$2"

func scan(row pgx.Row) (task.Task, error) {
	var t task.Task
	err := row.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.DueAt, &t.Tags, &t.ParentID, &t.CreatedAt, &t.UpdatedAt, &t.DeletedAt)
	if err != nil {
		return task.Task{}, dbError(err)
	}
	t.CreatedAt = t.CreatedAt.UTC()
	t.UpdatedAt = t.UpdatedAt.UTC()
	for _, p := range []*time.Time{t.DueAt, t.DeletedAt} {
		if p != nil {
			*p = p.UTC()
		}
	}
	return t, nil
}

func (s *Store) Get(ctx context.Context, id int) (task.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	return scan(s.Pool.QueryRow(ctx, selectOne, s.Owner, id))
}

type records struct {
	ctx   context.Context
	tx    pgx.Tx
	owner string
}

func rollback(tx pgx.Tx) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = tx.Rollback(ctx)
}

func (s *Store) Update(ctx context.Context, id int, f func(task.Records) error) error {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	tx, err := s.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return dbError(err)
	}
	defer rollback(tx)
	// Parent IDs are immutable. Serialize family writes on the root before reading the child.
	if id != 0 {
		var root int
		err = tx.QueryRow(ctx, `SELECT id FROM task.tasks WHERE owner_id=$1 AND id=(
    SELECT coalesce(parent_id,id) FROM task.tasks WHERE owner_id=$1 AND id=$2
  ) FOR UPDATE`, s.Owner, id).Scan(&root)
		if err != nil {
			return dbError(err)
		}
	}
	if err = f(&records{ctx, tx, s.Owner}); err != nil {
		return err
	}
	return dbError(tx.Commit(ctx))
}

func (r *records) Get(id int) (task.Task, error) {
	return scan(r.tx.QueryRow(r.ctx, selectOne+" FOR UPDATE", r.owner, id))
}

func (r *records) HasChildren(id int, incompleteOnly bool) (bool, error) {
	var found bool
	err := r.tx.QueryRow(r.ctx, `SELECT EXISTS(SELECT FROM task.tasks
 WHERE owner_id=$1 AND parent_id=$2 AND deleted_at IS NULL
 AND (NOT $3::boolean OR status <> 'done'))`, r.owner, id, incompleteOnly).Scan(&found)
	return found, dbError(err)
}

func (r *records) Put(t task.Task) (task.Task, error) {
	args := []any{r.owner, t.Title, t.Description, t.Status, t.Priority, t.DueAt, t.Tags, t.UpdatedAt, t.DeletedAt}
	if t.ID == 0 {
		return scan(r.tx.QueryRow(r.ctx, `INSERT INTO task.tasks
  (owner_id,title,description,status,priority,due_at,tags,updated_at,deleted_at,created_at,parent_id)
  VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$8,$10) RETURNING `+columns, append(args, t.ParentID)...))
	}
	return scan(r.tx.QueryRow(r.ctx, `UPDATE task.tasks SET title=$2,description=$3,status=$4,
 priority=$5,due_at=$6,tags=$7,updated_at=$8,deleted_at=$9 WHERE owner_id=$1 AND id=$10 RETURNING `+columns, append(args, t.ID)...))
}

func (s *Store) List(ctx context.Context, q task.Query) (task.Page, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	page := task.Page{Tasks: []task.Task{}, Page: q.Page, Limit: q.Limit}
	// Count and page must observe the same snapshot, even on an empty page.
	tx, err := s.Pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return page, dbError(err)
	}
	defer rollback(tx)
	where := ` FROM task.tasks WHERE owner_id=$1
 AND ($2='' OR status=$2) AND ($3='' OR priority=$3)
 AND ($4='' OR strpos(lower(title),lower($4))>0)
 AND ($5='' OR EXISTS(SELECT FROM unnest(tags) AS tag WHERE lower(regexp_replace(tag,'^[[:space:]]+|[[:space:]]+$','','g'))=lower($5)))`
	if q.Trash {
		where += " AND deleted_at IS NOT NULL"
	} else {
		where += " AND deleted_at IS NULL"
	}
	args := []any{s.Owner, q.Status, q.Priority, q.Search, q.Tag}
	err = tx.QueryRow(ctx, "SELECT count(*)"+where, args...).Scan(&page.Total)
	if err != nil {
		return page, dbError(err)
	}
	if page.Total == 0 || q.Page-1 > (page.Total-1)/q.Limit {
		return page, nil
	}
	field := map[string]string{"priority": "CASE priority WHEN 'low' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END", "created_at": "created_at", "updated_at": "updated_at"}[strings.TrimPrefix(q.Sort, "-")]
	dir := " ASC"
	if strings.HasPrefix(q.Sort, "-") {
		dir = " DESC"
	}
	rows, err := tx.Query(ctx, "SELECT "+columns+where+" ORDER BY "+field+dir+",id"+dir+" LIMIT $6 OFFSET $7", append(args, q.Limit, (q.Page-1)*q.Limit)...)
	if err != nil {
		return page, dbError(err)
	}
	defer rows.Close()
	for rows.Next() {
		row, err := scan(rows)
		if err != nil {
			return page, err
		}
		page.Tasks = append(page.Tasks, row)
	}
	return page, dbError(rows.Err())
}

func (s *Store) Summary(ctx context.Context) (task.Summary, error) {
	ctx, cancel := context.WithTimeout(ctx, s.Timeout)
	defer cancel()
	var counts task.Summary
	err := s.Pool.QueryRow(ctx, `SELECT count(*),
 count(*) FILTER (WHERE status='todo'),
 count(*) FILTER (WHERE status='in_progress'),
 count(*) FILTER (WHERE status='done')
 FROM task.tasks WHERE owner_id=$1 AND deleted_at IS NULL`, s.Owner).
		Scan(&counts.Total, &counts.Todo, &counts.InProgress, &counts.Done)
	return counts, dbError(err)
}
