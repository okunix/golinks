package link

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/okunix/golinks/util"
)

func scanLinkRow(rs util.RowScanner, link *Link) error {
	var createdAt string
	var latestVisit *string
	err := rs.Scan(
		&link.Id,
		&link.Name,
		&link.Slug,
		&link.Address,
		&createdAt,
		&link.Visits,
		&latestVisit,
	)
	if err != nil {
		return err
	}
	link.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	if latestVisit != nil {
		t, _ := time.Parse(time.RFC3339, *latestVisit)
		link.LatestVisit = &t
	}
	return nil
}

type LinkRepo interface {
	GetLinks(ctx context.Context, limit, offset int64) ([]*Link, int64, error)
	GetLinkBySlug(ctx context.Context, slug string) (*Link, error)
	GetLinkById(ctx context.Context, id int64) (*Link, error)
	AddLink(ctx context.Context, name, address, slug string) (int64, error)
	VisitLink(ctx context.Context, slug string, ipAddress *string) (*Link, error)
}

type LinkSqliteRepo struct {
	db *sql.DB
}

func NewLinkSqliteRepo(db *sql.DB) LinkRepo {
	return &LinkSqliteRepo{db: db}
}

func (repo *LinkSqliteRepo) GetLinks(
	ctx context.Context,
	limit, offset int64,
) ([]*Link, int64, error) {
	q := `select id, name, slug, address, created_at, visits, latest_visit from links_view limit $1 offset $2;`
	totalQ := `select count(*) from links_view;`
	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return []*Link{}, 0, err
	}
	defer tx.Commit()
	rows, err := tx.QueryContext(ctx, q, limit, offset)
	if err != nil {
		tx.Rollback()
		return []*Link{}, 0, err
	}
	links := make([]*Link, 0, limit)
	for rows.Next() {
		var link Link
		if err := scanLinkRow(rows, &link); err != nil {
			log.Printf("Failed to scan link row: %s", err.Error())
			continue
		}
		links = append(links, &link)
	}
	var total int64
	err = tx.QueryRowContext(ctx, totalQ).Scan(&total)
	if err != nil {
		return links, 0, err
	}
	tx.Commit()
	return links, total, nil
}

func (repo *LinkSqliteRepo) GetLinkBySlug(ctx context.Context, slug string) (*Link, error) {
	q := `select id, name, slug, address, created_at, visits, latest_visit from links_view where slug = $1;`
	var link Link
	err := scanLinkRow(repo.db.QueryRowContext(ctx, q, slug), &link)
	return &link, err
}

func (repo *LinkSqliteRepo) GetLinkById(ctx context.Context, id int64) (*Link, error) {
	q := `select id, name, slug, address, created_at, visits, latest_visit from links_view where id = $1;`
	var link Link
	err := scanLinkRow(repo.db.QueryRowContext(ctx, q, id), &link)
	return &link, err
}

func (repo *LinkSqliteRepo) AddLink(
	ctx context.Context,
	name, address, slug string,
) (int64, error) {
	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("failed to begin a transaction: %s", err.Error())
		return 0, err
	}
	defer tx.Commit()

	q := `insert into links(name, address, slug) values ($1, $2, $3) RETURNING id;`
	res, err := tx.ExecContext(ctx, q, name, address, slug)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	lastInsertId, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if slug != "" {
		return lastInsertId, tx.Commit()
	}
	updateSlug := `update links set slug = $1 where id = $2;`
	_, err = tx.ExecContext(ctx, updateSlug, util.EncodeBase62(lastInsertId), lastInsertId)
	if err != nil {
		tx.Rollback()
		log.Printf("failed to set slug from id: %s", err.Error())
		return 0, err
	}
	return lastInsertId, tx.Commit()
}

var (
	ErrLinkNotFound = errors.New("link not found")
)

func (repo *LinkSqliteRepo) VisitLink(
	ctx context.Context,
	slug string,
	ipAddress *string,
) (*Link, error) {
	selectQ := `SELECT id, name, slug, address, created_at, visits, latest_visit FROM links_view WHERE slug = $1;`
	insertQ := `INSERT INTO visits(link_id, ip_address) VALUES($1, $2);`
	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("failed to begin transaction: %s", err.Error())
		return nil, err
	}
	defer tx.Commit()

	var link Link
	err = scanLinkRow(tx.QueryRowContext(ctx, selectQ, slug), &link)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLinkNotFound
		}
		log.Printf("failed to query row in transaction: %s", err.Error())
		return nil, err
	}

	_, err = tx.ExecContext(ctx, insertQ, link.Id, ipAddress)
	if err != nil {
		log.Printf("failed to insert new visit log: %s", err.Error())
		tx.Rollback()
		return nil, err
	}

	return &link, err
}
