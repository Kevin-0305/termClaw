package db

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Group 对应 groups 表
type Group struct {
	ID        string  `json:"id"`
	ParentID  *string `json:"parentId"`
	Name      string  `json:"name"`
	Icon      string  `json:"icon"`
	SortOrder int     `json:"sortOrder"`
	CreatedAt string  `json:"createdAt"`
}

// Connection 对应 connections 表（密码字段已解密为字符串）
type Connection struct {
	ID                  string   `json:"id"`
	GroupID             *string  `json:"groupId"`
	Name                string   `json:"name"`
	Protocol            string   `json:"protocol"`
	Host                string   `json:"host"`
	Port                int      `json:"port"`
	Username            string   `json:"username"`
	AuthType            string   `json:"authType"`
	Password            string   `json:"password,omitempty"`       // 前端传入/展示，存库前加密
	PrivateKeyPath      string   `json:"privateKeyPath"`
	PrivateKeyPass      string   `json:"privateKeyPass,omitempty"` // 存库前加密
	JumpHost            *string  `json:"jumpHost"`
	KeepAlive           int      `json:"keepAlive"`
	Encoding            string   `json:"encoding"`
	TerminalType        string   `json:"terminalType"`
	Tags                []string `json:"tags"`
	SortOrder           int      `json:"sortOrder"`
	CreatedAt           string   `json:"createdAt"`
	UpdatedAt           string   `json:"updatedAt"`
}

// ConnectionTreeNode 用于前端树形结构
type ConnectionTreeNode struct {
	Group       *Group               `json:"group,omitempty"`
	Connection  *Connection          `json:"connection,omitempty"`
	Children    []ConnectionTreeNode `json:"children,omitempty"`
	Type        string               `json:"type"` // "group" | "connection"
}

// ---- Groups CRUD ----

func (d *DB) ListGroups() ([]Group, error) {
	rows, err := d.conn.Query(`SELECT id, parent_id, name, icon, sort_order, created_at FROM groups ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []Group
	for rows.Next() {
		var g Group
		var parentID sql.NullString
		if err := rows.Scan(&g.ID, &parentID, &g.Name, &g.Icon, &g.SortOrder, &g.CreatedAt); err != nil {
			return nil, err
		}
		if parentID.Valid {
			g.ParentID = &parentID.String
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}

func (d *DB) SaveGroup(g Group) (Group, error) {
	if g.ID == "" {
		g.ID = uuid.NewString()
		g.CreatedAt = time.Now().Format(time.RFC3339)
	}
	var parentID interface{}
	if g.ParentID != nil {
		parentID = *g.ParentID
	}
	_, err := d.conn.Exec(`
		INSERT INTO groups (id, parent_id, name, icon, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			parent_id  = excluded.parent_id,
			name       = excluded.name,
			icon       = excluded.icon,
			sort_order = excluded.sort_order`,
		g.ID, parentID, g.Name, g.Icon, g.SortOrder, g.CreatedAt)
	return g, err
}

func (d *DB) DeleteGroup(id string) error {
	_, err := d.conn.Exec(`DELETE FROM groups WHERE id = ?`, id)
	return err
}

// ---- Connections CRUD ----

func (d *DB) ListConnections() ([]Connection, error) {
	rows, err := d.conn.Query(`
		SELECT id, group_id, name, protocol, host, port, username,
		       auth_type, private_key_path, jump_host_json,
		       keep_alive, encoding, terminal_type, tags_json,
		       sort_order, created_at, updated_at
		FROM connections ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conns []Connection
	for rows.Next() {
		var c Connection
		var groupID sql.NullString
		var jumpHost, tagsJSON string
		if err := rows.Scan(
			&c.ID, &groupID, &c.Name, &c.Protocol, &c.Host, &c.Port,
			&c.Username, &c.AuthType, &c.PrivateKeyPath,
			&jumpHost, &c.KeepAlive, &c.Encoding, &c.TerminalType,
			&tagsJSON, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if groupID.Valid {
			c.GroupID = &groupID.String
		}
		if jumpHost != "" {
			c.JumpHost = &jumpHost
		}
		_ = json.Unmarshal([]byte(tagsJSON), &c.Tags)
		conns = append(conns, c)
	}
	return conns, rows.Err()
}

// GetConnectionRaw 返回含加密密码的原始行（供 SSH 连接使用）
func (d *DB) GetConnectionRaw(id string) (Connection, []byte, []byte, error) {
	var c Connection
	var groupID sql.NullString
	var jumpHost, tagsJSON string
	var encPwd, encKeyPass []byte

	err := d.conn.QueryRow(`
		SELECT id, group_id, name, protocol, host, port, username,
		       auth_type, password, private_key_path, private_key_passphrase,
		       jump_host_json, keep_alive, encoding, terminal_type, tags_json,
		       sort_order, created_at, updated_at
		FROM connections WHERE id = ?`, id).Scan(
		&c.ID, &groupID, &c.Name, &c.Protocol, &c.Host, &c.Port,
		&c.Username, &c.AuthType, &encPwd, &c.PrivateKeyPath, &encKeyPass,
		&jumpHost, &c.KeepAlive, &c.Encoding, &c.TerminalType,
		&tagsJSON, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return c, nil, nil, err
	}
	if groupID.Valid {
		c.GroupID = &groupID.String
	}
	if jumpHost != "" {
		c.JumpHost = &jumpHost
	}
	_ = json.Unmarshal([]byte(tagsJSON), &c.Tags)
	return c, encPwd, encKeyPass, nil
}

func (d *DB) SaveConnection(c Connection, encPwd, encKeyPass []byte) (Connection, error) {
	now := time.Now().Format(time.RFC3339)
	if c.ID == "" {
		c.ID = uuid.NewString()
		c.CreatedAt = now
	}
	c.UpdatedAt = now

	tagsJSON, _ := json.Marshal(c.Tags)
	var groupID interface{}
	if c.GroupID != nil {
		groupID = *c.GroupID
	}
	var jumpHost interface{}
	if c.JumpHost != nil {
		jumpHost = *c.JumpHost
	}

	_, err := d.conn.Exec(`
		INSERT INTO connections (
			id, group_id, name, protocol, host, port, username,
			auth_type, password, private_key_path, private_key_passphrase,
			jump_host_json, keep_alive, encoding, terminal_type, tags_json,
			sort_order, created_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			group_id               = excluded.group_id,
			name                   = excluded.name,
			protocol               = excluded.protocol,
			host                   = excluded.host,
			port                   = excluded.port,
			username               = excluded.username,
			auth_type              = excluded.auth_type,
			password               = excluded.password,
			private_key_path       = excluded.private_key_path,
			private_key_passphrase = excluded.private_key_passphrase,
			jump_host_json         = excluded.jump_host_json,
			keep_alive             = excluded.keep_alive,
			encoding               = excluded.encoding,
			terminal_type          = excluded.terminal_type,
			tags_json              = excluded.tags_json,
			sort_order             = excluded.sort_order,
			updated_at             = excluded.updated_at`,
		c.ID, groupID, c.Name, c.Protocol, c.Host, c.Port, c.Username,
		c.AuthType, encPwd, c.PrivateKeyPath, encKeyPass,
		jumpHost, c.KeepAlive, c.Encoding, c.TerminalType, string(tagsJSON),
		c.SortOrder, c.CreatedAt, c.UpdatedAt,
	)
	return c, err
}

func (d *DB) DeleteConnection(id string) error {
	_, err := d.conn.Exec(`DELETE FROM connections WHERE id = ?`, id)
	return err
}

// ---- Settings ----

func (d *DB) GetSetting(key string) (string, error) {
	var value string
	err := d.conn.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

func (d *DB) SetSetting(key, value string) error {
	_, err := d.conn.Exec(`
		INSERT INTO settings(key, value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}
