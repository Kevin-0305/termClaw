package main

import (
	"context"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"termClaw/internal/crypto"
	"termClaw/internal/db"
	internalssh "termClaw/internal/ssh"
)

// App 是 Wails 应用的根结构体，所有暴露给前端的方法都定义在此
type App struct {
	ctx        context.Context
	db         *db.DB
	sshManager *internalssh.Manager
	masterKey  string // 主加密口令，由设备标识派生
}

// NewApp 创建 App 实例（在 main.go 中调用）
func NewApp() *App {
	return &App{}
}

// startup 由 Wails 在应用启动后调用
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.masterKey = deriveMasterKey()
	a.sshManager = internalssh.NewManager()

	database, err := db.New()
	if err != nil {
		runtime.LogErrorf(ctx, "数据库初始化失败: %v", err)
		return
	}
	a.db = database
}

// shutdown 由 Wails 在应用退出前调用
func (a *App) shutdown(ctx context.Context) {
	if a.sshManager != nil {
		a.sshManager.CloseAll()
	}
	if a.db != nil {
		_ = a.db.Close()
	}
}

// deriveMasterKey 从机器信息派生主密钥（简化版，生产可用 machineID 库）
func deriveMasterKey() string {
	hostname, _ := os.Hostname()
	home, _ := os.UserHomeDir()
	seed := hostname + "|" + home + "|termClaw-v1"
	return seed
}

// ============================================================
// 连接 & 分组管理
// ============================================================

// GetConnectionTree 返回分组 + 连接列表（供前端渲染树）
func (a *App) GetConnectionTree() (map[string]interface{}, error) {
	groups, err := a.db.ListGroups()
	if err != nil {
		return nil, err
	}
	conns, err := a.db.ListConnections()
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"groups":      groups,
		"connections": conns,
	}, nil
}

// SaveGroup 新建或更新分组
func (a *App) SaveGroup(g db.Group) (db.Group, error) {
	return a.db.SaveGroup(g)
}

// DeleteGroup 删除分组（及其下所有子分组）
func (a *App) DeleteGroup(id string) error {
	return a.db.DeleteGroup(id)
}

// SaveConnection 新建或更新连接（明文密码由后端加密后存储）
func (a *App) SaveConnection(c db.Connection) (db.Connection, error) {
	var encPwd, encKeyPass []byte
	var err error
	if c.Password != "" {
		encPwd, err = crypto.EncryptString(c.Password, a.masterKey)
		if err != nil {
			return c, fmt.Errorf("encrypt password: %w", err)
		}
		c.Password = "" // 不回传明文给前端
	}
	if c.PrivateKeyPass != "" {
		encKeyPass, err = crypto.EncryptString(c.PrivateKeyPass, a.masterKey)
		if err != nil {
			return c, fmt.Errorf("encrypt key passphrase: %w", err)
		}
		c.PrivateKeyPass = ""
	}
	return a.db.SaveConnection(c, encPwd, encKeyPass)
}

// DeleteConnection 删除连接配置
func (a *App) DeleteConnection(id string) error {
	return a.db.DeleteConnection(id)
}

// TestConnection 测试连接是否可达
func (a *App) TestConnection(id string) error {
	opts, err := a.buildConnectOptions(id)
	if err != nil {
		return err
	}
	return internalssh.TestConnect(opts)
}

// ============================================================
// SSH 会话
// ============================================================

// OpenSSHSession 打开 SSH 会话，返回 sessionId
func (a *App) OpenSSHSession(connectionID string) (string, error) {
	opts, err := a.buildConnectOptions(connectionID)
	if err != nil {
		return "", err
	}

	var sessionID string
	sess, err := internalssh.Connect(a.ctx, connectionID, opts,
		// 输出回调 → Wails Event
		func(data []byte) {
			runtime.EventsEmit(a.ctx, "terminal:output", map[string]interface{}{
				"sessionId": sessionID,
				"data":      string(data),
			})
		},
		// 断开回调
		func(id string) {
			runtime.EventsEmit(a.ctx, "terminal:closed", map[string]interface{}{
				"sessionId": id,
			})
			a.sshManager.Remove(id)
		},
	)
	if err != nil {
		return "", err
	}

	sessionID = sess.ID
	a.sshManager.Add(sess)
	return sessionID, nil
}

// WriteToSession 将用户输入写入终端
func (a *App) WriteToSession(sessionID string, data string) error {
	sess, err := a.sshManager.Get(sessionID)
	if err != nil {
		return err
	}
	return sess.Write(data)
}

// ResizeSession 调整终端 PTY 大小
func (a *App) ResizeSession(sessionID string, cols int, rows int) error {
	sess, err := a.sshManager.Get(sessionID)
	if err != nil {
		return err
	}
	return sess.Resize(cols, rows)
}

// CloseSession 主动关闭会话
func (a *App) CloseSession(sessionID string) error {
	a.sshManager.CloseAndRemove(sessionID)
	return nil
}

// GetActiveSessions 获取所有活跃会话信息
func (a *App) GetActiveSessions() []internalssh.Info {
	return a.sshManager.ListInfo()
}

// ============================================================
// 脚本片段
// ============================================================

func (a *App) GetSnippets(category string) ([]db.Snippet, error) {
	return a.db.ListSnippets(category)
}

func (a *App) SaveSnippet(s db.Snippet) (db.Snippet, error) {
	return a.db.SaveSnippet(s)
}

func (a *App) DeleteSnippet(id string) error {
	return a.db.DeleteSnippet(id)
}

// SendSnippetToTerminal 将脚本内容发送到指定终端
func (a *App) SendSnippetToTerminal(sessionID string, snippetID string) error {
	snippets, err := a.db.ListSnippets("")
	if err != nil {
		return err
	}
	for _, s := range snippets {
		if s.ID == snippetID {
			return a.WriteToSession(sessionID, s.Content+"\n")
		}
	}
	return fmt.Errorf("snippet not found: %s", snippetID)
}

// ============================================================
// 设置
// ============================================================

func (a *App) GetSetting(key string) (string, error) {
	return a.db.GetSetting(key)
}

func (a *App) SetSetting(key string, value string) error {
	return a.db.SetSetting(key, value)
}

func (a *App) GetAppVersion() string {
	return "0.1.0"
}

// ============================================================
// 内部工具
// ============================================================

func (a *App) buildConnectOptions(connectionID string) (internalssh.ConnectOptions, error) {
	conn, encPwd, encKeyPass, err := a.db.GetConnectionRaw(connectionID)
	if err != nil {
		return internalssh.ConnectOptions{}, fmt.Errorf("connection not found: %w", err)
	}

	var password, keyPass string
	if len(encPwd) > 0 {
		password, err = crypto.DecryptString(encPwd, a.masterKey)
		if err != nil {
			return internalssh.ConnectOptions{}, fmt.Errorf("decrypt password: %w", err)
		}
	}
	if len(encKeyPass) > 0 {
		keyPass, err = crypto.DecryptString(encKeyPass, a.masterKey)
		if err != nil {
			return internalssh.ConnectOptions{}, fmt.Errorf("decrypt key pass: %w", err)
		}
	}

	var privateKey string
	if conn.PrivateKeyPath != "" {
		keyBytes, err := os.ReadFile(conn.PrivateKeyPath)
		if err != nil {
			return internalssh.ConnectOptions{}, fmt.Errorf("read private key: %w", err)
		}
		privateKey = string(keyBytes)
	}

	return internalssh.ConnectOptions{
		Host:           conn.Host,
		Port:           conn.Port,
		Username:       conn.Username,
		AuthType:       conn.AuthType,
		Password:       password,
		PrivateKey:     privateKey,
		PrivateKeyPass: keyPass,
		KeepAlive:      conn.KeepAlive,
		TerminalType:   conn.TerminalType,
		Encoding:       conn.Encoding,
	}, nil
}
