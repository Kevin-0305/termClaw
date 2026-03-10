package ssh

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// SessionStatus 会话状态
type SessionStatus string

const (
	StatusConnecting   SessionStatus = "connecting"
	StatusConnected    SessionStatus = "connected"
	StatusDisconnected SessionStatus = "disconnected"
	StatusError        SessionStatus = "error"
)

// Session 代表一个 SSH 终端会话
type Session struct {
	ID         string
	ConnID     string
	Status     SessionStatus
	client     *gossh.Client
	session    *gossh.Session
	stdin      io.WriteCloser
	mu         sync.Mutex
	cancelFunc context.CancelFunc
	onOutput   func(data []byte) // 输出回调
	onClose    func(id string)   // 关闭回调
}

// ConnectOptions SSH 连接参数（密码已解密）
type ConnectOptions struct {
	Host           string
	Port           int
	Username       string
	AuthType       string // password | key | agent
	Password       string
	PrivateKey     string // 私钥内容（已从文件读取）
	PrivateKeyPass string
	KeepAlive      int
	TerminalType   string
	Encoding       string
}

// Connect 建立 SSH 连接并开启 PTY
func Connect(ctx context.Context, connID string, opts ConnectOptions, onOutput func([]byte), onClose func(string)) (*Session, error) {
	authMethods, err := buildAuthMethods(opts)
	if err != nil {
		return nil, fmt.Errorf("ssh auth: %w", err)
	}

	config := &gossh.ClientConfig{
		User:            opts.Username,
		Auth:            authMethods,
		HostKeyCallback: hostKeyCallback(),
		Timeout:         15 * time.Second,
	}

	addr := fmt.Sprintf("%s:%d", opts.Host, opts.Port)
	client, err := gossh.Dial("tcp", addr, config)
	if err != nil {
		return nil, fmt.Errorf("ssh dial: %w", err)
	}

	sshSession, err := client.NewSession()
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("ssh new session: %w", err)
	}

	// 请求 PTY
	termType := opts.TerminalType
	if termType == "" {
		termType = "xterm-256color"
	}
	if err = sshSession.RequestPty(termType, 40, 120, gossh.TerminalModes{
		gossh.ECHO:          1,
		gossh.TTY_OP_ISPEED: 14400,
		gossh.TTY_OP_OSPEED: 14400,
	}); err != nil {
		sshSession.Close()
		client.Close()
		return nil, fmt.Errorf("ssh pty: %w", err)
	}

	stdin, err := sshSession.StdinPipe()
	if err != nil {
		sshSession.Close()
		client.Close()
		return nil, fmt.Errorf("ssh stdin pipe: %w", err)
	}

	// stdout + stderr 合并输出
	sshSession.Stdout = &outputWriter{fn: onOutput}
	sshSession.Stderr = &outputWriter{fn: onOutput}

	if err = sshSession.Shell(); err != nil {
		sshSession.Close()
		client.Close()
		return nil, fmt.Errorf("ssh shell: %w", err)
	}

	sessCtx, cancel := context.WithCancel(ctx)

	s := &Session{
		ID:         uuid.NewString(),
		ConnID:     connID,
		Status:     StatusConnected,
		client:     client,
		session:    sshSession,
		stdin:      stdin,
		cancelFunc: cancel,
		onOutput:   onOutput,
		onClose:    onClose,
	}

	// 保活
	if opts.KeepAlive > 0 {
		go s.keepAlive(sessCtx, time.Duration(opts.KeepAlive)*time.Second)
	}

	// 等待会话结束
	go func() {
		_ = sshSession.Wait()
		s.mu.Lock()
		s.Status = StatusDisconnected
		s.mu.Unlock()
		cancel()
		if onClose != nil {
			onClose(s.ID)
		}
	}()

	return s, nil
}

// Write 向远程终端写入数据（用户键入）
func (s *Session) Write(data string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Status != StatusConnected {
		return fmt.Errorf("session not connected")
	}
	_, err := io.WriteString(s.stdin, data)
	return err
}

// Resize 调整 PTY 尺寸
func (s *Session) Resize(cols, rows int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session == nil {
		return nil
	}
	return s.session.WindowChange(rows, cols)
}

// Close 主动关闭会话
func (s *Session) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancelFunc != nil {
		s.cancelFunc()
	}
	if s.session != nil {
		_ = s.session.Close()
	}
	if s.client != nil {
		_ = s.client.Close()
	}
	s.Status = StatusDisconnected
}

// Info 返回会话摘要（供前端展示）
type Info struct {
	ID     string        `json:"id"`
	ConnID string        `json:"connId"`
	Status SessionStatus `json:"status"`
}

func (s *Session) Info() Info {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Info{ID: s.ID, ConnID: s.ConnID, Status: s.Status}
}

// ---- 内部工具 ----

func buildAuthMethods(opts ConnectOptions) ([]gossh.AuthMethod, error) {
	switch opts.AuthType {
	case "password":
		return []gossh.AuthMethod{
			gossh.Password(opts.Password),
			gossh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range questions {
					answers[i] = opts.Password
				}
				return answers, nil
			}),
		}, nil
	case "key":
		var signer gossh.Signer
		var err error
		keyBytes := []byte(opts.PrivateKey)
		if opts.PrivateKeyPass != "" {
			signer, err = gossh.ParsePrivateKeyWithPassphrase(keyBytes, []byte(opts.PrivateKeyPass))
		} else {
			signer, err = gossh.ParsePrivateKey(keyBytes)
		}
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
		return []gossh.AuthMethod{gossh.PublicKeys(signer)}, nil
	default:
		return nil, fmt.Errorf("unsupported auth type: %s", opts.AuthType)
	}
}

func hostKeyCallback() gossh.HostKeyCallback {
	khPath := knownHostsPath()
	if _, err := os.Stat(khPath); os.IsNotExist(err) {
		// 文件不存在时自动接受（首次连接），生产环境应提示用户确认
		return gossh.InsecureIgnoreHostKey() //nolint:gosec
	}
	cb, err := knownhosts.New(khPath)
	if err != nil {
		return gossh.InsecureIgnoreHostKey() //nolint:gosec
	}
	return cb
}

func knownHostsPath() string {
	home, _ := os.UserHomeDir()
	return home + "/.ssh/known_hosts"
}

func (s *Session) keepAlive(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.mu.Lock()
			alive := s.Status == StatusConnected
			s.mu.Unlock()
			if !alive {
				return
			}
			_, _, _ = s.client.SendRequest("keepalive@openssh.com", true, nil)
		}
	}
}

// outputWriter 将 io.Write 转为回调
type outputWriter struct{ fn func([]byte) }

func (w *outputWriter) Write(p []byte) (int, error) {
	if w.fn != nil {
		buf := make([]byte, len(p))
		copy(buf, p)
		w.fn(buf)
	}
	return len(p), nil
}

// TestConnect 仅测试能否连通，不开 PTY
func TestConnect(opts ConnectOptions) error {
	authMethods, err := buildAuthMethods(opts)
	if err != nil {
		return err
	}
	config := &gossh.ClientConfig{
		User:            opts.Username,
		Auth:            authMethods,
		HostKeyCallback: gossh.InsecureIgnoreHostKey(), //nolint:gosec
		Timeout:         10 * time.Second,
	}
	addr := fmt.Sprintf("%s:%d", opts.Host, opts.Port)
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return fmt.Errorf("tcp connect: %w", err)
	}
	defer conn.Close()
	c, chans, reqs, err := gossh.NewClientConn(conn, addr, config)
	if err != nil {
		return fmt.Errorf("ssh handshake: %w", err)
	}
	gossh.NewClient(c, chans, reqs).Close()
	return nil
}
