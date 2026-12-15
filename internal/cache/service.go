package cache

import (
	"fmt"
	"gacor/internal/process"
	"net"
	"path/filepath"
	"strconv"
	"time"
)

const DefaultPort = 6379

// Start menjalankan redis-server di loopback. Password tidak disimpan di config.
func Start(version string, port int) error {
	if port == 0 {
		port = DefaultPort
	}
	if !IsInstalled(version) {
		return fmt.Errorf("Redis %s is not installed; run: gacor cache use", version)
	}
	if running, _ := process.IsRunning("redis"); running {
		return nil
	}
	if portInUse(port) {
		return fmt.Errorf("port %d is already in use; stop other applications using this port first", port)
	}

	exe := ServerPath(version)
	args := []string{"--port", strconv.Itoa(port), "--bind", "127.0.0.1"}
	if err := process.StartBackground("redis", exe, args, filepath.Dir(exe), nil); err != nil {
		return fmt.Errorf("failed to start Redis %s: %w", version, err)
	}
	return nil
}

// Stop menghentikan proses Redis lewat PID file, sama seperti PHP dan Nginx.
func Stop() error {
	return process.Stop("redis")
}

func IsRunning() (bool, int) {
	return process.IsRunning("redis")
}

func portInUse(port int) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 300*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}