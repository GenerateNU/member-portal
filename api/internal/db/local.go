package db

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
)

type localPostgres struct {
	pg      *embeddedpostgres.EmbeddedPostgres
	url     string
	dataDir string
}

const (
	localUser     = "postgres"
	localPassword = "postgres"
	localDatabase = "member_portal"
)

func startLocalPostgres(dir string, port uint32) (*localPostgres, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	dataDir := filepath.Join(root, "data")
	binDir := filepath.Join(root, "bin")

	// A killed previous run can leave its server holding the port.
	if portInUse(port) {
		if err := stopOrphan(binDir, dataDir); err != nil || portInUse(port) {
			return nil, fmt.Errorf("port %d is already in use (set LOCAL_DB_PORT to use another)", port)
		}
	}

	logFile, err := os.OpenFile(filepath.Join(root, "postgres.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}

	pg := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Version(embeddedpostgres.V17).
		Port(port).
		Username(localUser).
		Password(localPassword).
		Database(localDatabase).
		RuntimePath(filepath.Join(root, "runtime")).
		BinariesPath(binDir).
		DataPath(dataDir).
		StartTimeout(60 * time.Second).
		Logger(logFile))

	if err := pg.Start(); err != nil {
		return nil, err
	}
	return &localPostgres{
		pg:      pg,
		dataDir: dataDir,
		url: fmt.Sprintf("postgres://%s:%s@localhost:%d/%s?sslmode=disable",
			localUser, localPassword, port, localDatabase),
	}, nil
}

func (l *localPostgres) stop() error { return l.pg.Stop() }

func portInUse(port uint32) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("localhost:%d", port), 500*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func stopOrphan(binDir, dataDir string) error {
	if _, err := os.Stat(filepath.Join(dataDir, "postmaster.pid")); err != nil {
		return errors.New("port held by another process")
	}
	return exec.Command(filepath.Join(binDir, "bin", "pg_ctl"), "stop", "-D", dataDir, "-m", "fast", "-w").Run()
}

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
