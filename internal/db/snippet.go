package db

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Snippet 对应 snippets 表
type Snippet struct {
	ID          string   `json:"id"`
	Category    string   `json:"category"`
	Title       string   `json:"title"`
	Content     string   `json:"content"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	SortOrder   int      `json:"sortOrder"`
	CreatedAt   string   `json:"createdAt"`
	UpdatedAt   string   `json:"updatedAt"`
}

func (d *DB) ListSnippets(category string) ([]Snippet, error) {
	query := `SELECT id, category, title, content, description, tags_json, sort_order, created_at, updated_at FROM snippets`
	args := []interface{}{}
	if category != "" && category != "all" {
		query += ` WHERE category = ?`
		args = append(args, category)
	}
	query += ` ORDER BY sort_order, title`

	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var snippets []Snippet
	for rows.Next() {
		var s Snippet
		var tagsJSON string
		if err := rows.Scan(&s.ID, &s.Category, &s.Title, &s.Content, &s.Description, &tagsJSON, &s.SortOrder, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(tagsJSON), &s.Tags)
		snippets = append(snippets, s)
	}
	return snippets, rows.Err()
}

func (d *DB) SaveSnippet(s Snippet) (Snippet, error) {
	now := time.Now().Format(time.RFC3339)
	if s.ID == "" {
		s.ID = uuid.NewString()
		s.CreatedAt = now
	}
	s.UpdatedAt = now

	tagsJSON, _ := json.Marshal(s.Tags)
	_, err := d.conn.Exec(`
		INSERT INTO snippets (id, category, title, content, description, tags_json, sort_order, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			category    = excluded.category,
			title       = excluded.title,
			content     = excluded.content,
			description = excluded.description,
			tags_json   = excluded.tags_json,
			sort_order  = excluded.sort_order,
			updated_at  = excluded.updated_at`,
		s.ID, s.Category, s.Title, s.Content, s.Description, string(tagsJSON), s.SortOrder, s.CreatedAt, s.UpdatedAt,
	)
	return s, err
}

func (d *DB) DeleteSnippet(id string) error {
	_, err := d.conn.Exec(`DELETE FROM snippets WHERE id = ?`, id)
	return err
}
