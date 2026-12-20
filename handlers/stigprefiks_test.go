package handlers

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Ein naken rotstig i ein mal verkar på rota og ingen annan stad.
// Bak stigrutaren på heim (KJERNEKRAFT_BASE=/kjernekraft) peikar han
// ut av appen, og ingen merkar det fyrr nokon trykkjer. Adressor til
// appen sjølv gjeng gjennom `{{url "..."}}` eller `{{asset "..."}}`.
var rotstig = regexp.MustCompile(
	`\b(href|src|action|formaction|hx-(get|post|put|delete|patch)|` +
		`data-endepunkt)="/[^/]|\bfetch\(\s*['"]/[^/]`)

func TestIngenMalPeikarPaaRota(t *testing.T) {
	err := filepath.WalkDir("templates", func(sti string,
		d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(sti, ".html") {
			return err
		}
		b, err := os.ReadFile(sti)
		if err != nil {
			return err
		}
		utan := malkomm.ReplaceAllString(string(b), " ")
		for _, treff := range rotstig.FindAllString(utan, -1) {
			t.Errorf("%s: %s… — bruk {{url \"/…\"}}", sti, treff)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
