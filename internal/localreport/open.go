// Package localreport writes private, standalone reports and launches the system browser.
package localreport

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func Open(w io.Writer, prefix string, render func(io.Writer) error) error {
	f, err := os.CreateTemp("", prefix+"-*.html")
	if err != nil {
		return err
	}
	path, err := filepath.Abs(f.Name())
	if err == nil {
		err = render(f)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(f.Name())
		return err
	}
	fmt.Fprintln(w, "Local report", path)
	cmd := exec.Command("xdg-open", path)
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	}
	if err := cmd.Start(); err == nil {
		go cmd.Wait()
	} else {
		fmt.Fprintln(os.Stderr, "Open the report file manually.")
	}
	return nil
}
