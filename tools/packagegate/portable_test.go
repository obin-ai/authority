package packagegate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Check the packages a standalone host actually builds. A workspace can
// conceal an undeclared dependency, so each module must stand on its own.
func TestStandaloneAuthorityDependencyClosure(t *testing.T) {
	for _, name := range []string{"credentials", "delivery"} {
		t.Run(name, func(t *testing.T) {
			cmd := exec.Command("go", "list", "-mod=readonly", "-deps", "-test", "-f", "{{with .Module}}{{.Path}} {{with .Replace}}{{.Path}}{{end}}{{end}}", "./...")
			cmd.Dir = filepath.Join("..", "..", "libraries", name, "go")
			cmd.Env = append(os.Environ(), "GOWORK=off")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("cannot resolve standalone packages: %v\n%s", err, out)
			}
			for _, path := range strings.Fields(string(out)) {
				if strings.HasPrefix(path, "github.com/codefly-dev/") {
					t.Fatalf("standalone host pulls in %s", path)
				}
			}
		})
	}
}
