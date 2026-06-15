package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"

	"github.com/xiongQvQ/LogDash/internal/model"
	"github.com/oklog/ulid/v2"
)

func GenerateAPIKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func GenerateID() (string, error) {
	u, err := ulid.New(ulid.Timestamp(time.Now().UTC()), rand.Reader)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

func (s *Store) CreateProject(ctx context.Context, name, description string) (*model.Project, error) {
	id, err := GenerateID()
	if err != nil {
		return nil, err
	}
	apiKey, err := GenerateAPIKey()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO projects (id, name, api_key, description, created_at, updated_at) VALUES (?,?,?,?,?,?)`,
		id, name, apiKey, description, now, now,
	)
	if err != nil {
		return nil, err
	}
	return &model.Project{
		ID:          id,
		Name:        name,
		APIKey:      apiKey,
		Description: description,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}, nil
}

func (s *Store) GetProjectByAPIKey(ctx context.Context, apiKey string) (*model.Project, error) {
	p := &model.Project{}
	var ca, ua string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, api_key, description, created_at, updated_at FROM projects WHERE api_key = ?`,
		apiKey,
	).Scan(&p.ID, &p.Name, &p.APIKey, &p.Description, &ca, &ua)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, ca)
	p.UpdatedAt, _ = time.Parse(time.RFC3339Nano, ua)
	return p, nil
}

func (s *Store) GetProject(ctx context.Context, id string) (*model.Project, error) {
	p := &model.Project{}
	var ca, ua string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, api_key, description, created_at, updated_at FROM projects WHERE id = ?`,
		id,
	).Scan(&p.ID, &p.Name, &p.APIKey, &p.Description, &ca, &ua)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, ca)
	p.UpdatedAt, _ = time.Parse(time.RFC3339Nano, ua)
	return p, nil
}

func (s *Store) ListProjects(ctx context.Context) ([]model.Project, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, api_key, description, created_at, updated_at FROM projects ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []model.Project
	for rows.Next() {
		var p model.Project
		var ca, ua string
		if err := rows.Scan(&p.ID, &p.Name, &p.APIKey, &p.Description, &ca, &ua); err != nil {
			return nil, err
		}
		p.CreatedAt, _ = time.Parse(time.RFC3339Nano, ca)
		p.UpdatedAt, _ = time.Parse(time.RFC3339Nano, ua)
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func (s *Store) DeleteProject(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id)
	return err
}
