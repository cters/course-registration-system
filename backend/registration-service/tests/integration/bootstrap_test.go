package integration

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

var (
	dsn string
	db  *sql.DB
)

func findModuleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found from %s upwards", dir)
		}
		dir = parent
	}
}

func RunGooseCmd(cmd string) error {
	moduleRoot, err := findModuleRoot()
	if err != nil {
		return err
	}

	migrationsDir := filepath.Join(
		moduleRoot,
		"internal",
		"registration",
		"infrastructure",
		"persistence",
		"schema",
	)
	// Use DownTo 0 then Up for a full clean state
	if cmd == "reset" {
		// down to 0
		c1 := exec.Command("goose", "-dir", migrationsDir, "postgres", dsn, "down-to", "0")
		c1.Dir = moduleRoot
		// Silence goose stdout during tests unless TEST_VERBOSE is set
		if os.Getenv("TEST_VERBOSE") != "" {
			c1.Stdout = os.Stdout
			c1.Stderr = os.Stderr
		} else {
			c1.Stdout = io.Discard
			c1.Stderr = io.Discard
		}
		if err := c1.Run(); err != nil {
			return err
		}
		// up
		c2 := exec.Command("goose", "-dir", migrationsDir, "postgres", dsn, "up")
		c2.Dir = moduleRoot
		if os.Getenv("TEST_VERBOSE") != "" {
			c2.Stdout = os.Stdout
			c2.Stderr = os.Stderr
		} else {
			c2.Stdout = io.Discard
			c2.Stderr = io.Discard
		}
		return c2.Run()
	}

	c := exec.Command("goose", "-dir", migrationsDir, "postgres", dsn, cmd)
	c.Dir = moduleRoot
	if os.Getenv("TEST_VERBOSE") != "" {
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
	} else {
		c.Stdout = io.Discard
		c.Stderr = io.Discard
	}
	return c.Run()
}

// TestMain prepares the DB once for the integration test run. Individual tests
// will reset DB to a clean seeded state as needed to preserve isolation.
func TestMain(m *testing.M) {
	// read DSN from env (set in CI/docker-compose.test.yml). Provide defaults for local dev.
	host := getEnv("TEST_DB_HOST", "localhost")
	port := getEnv("TEST_DB_PORT", "5434")
	user := getEnv("TEST_DB_USER", "registration_user")
	pass := getEnv("TEST_DB_PASSWORD", "registration_pass")
	name := getEnv("TEST_DB_NAME", "registration_db")
	ssl := getEnv("TEST_DB_SSLMODE", "disable")
	dsn = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, pass, host, port, name, ssl)

	// ensure migrations can run; run a reset to create the schema + seed once
	if err := RunGooseCmd("reset"); err != nil {
		panic(err)
	}

	// open DB connection used by tests
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open test database: %v\n", err)
		os.Exit(2)
	}
	require.NoError(nil, db.Ping())

	// Initialize gRPC clients for course-service and auth-service
	// These are optional - tests will work without them but with limited functionality
	if err := initGRPCClients(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: failed to initialize gRPC clients: %v\n", err)
		fmt.Fprintln(os.Stderr, "tests will run with nil gRPC clients (hard rule tests may be skipped)")
	}
	defer closeGRPCClients()

	// wait a short moment so external services (if any) are ready
	time.Sleep(150 * time.Millisecond)

	code := m.Run()

	_ = db.Close()
	os.Exit(code)
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
