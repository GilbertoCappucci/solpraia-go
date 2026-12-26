package simulator

import (
	"os"
	"path/filepath"
	"testing"
)

func loadTestCatalog(t *testing.T) *Catalog {
	t.Helper()
	root := moduleRoot(t)
	cat, err := LoadCatalog(
		filepath.Join(root, "catalog/simulator/human-template.json"),
		filepath.Join(root, "catalog/simulator/pools.json"),
	)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

func TestGenerateIndexedByIndex(t *testing.T) {
	cat := loadTestCatalog(t)
	a1, err := GenerateHuman(cat, GenerateOpts{BatchID: "t", Index: 1, Count: 2, PersonalityRNGSeed: 42, Password: "pw"})
	if err != nil {
		t.Fatal(err)
	}
	a2, _ := GenerateHuman(cat, GenerateOpts{BatchID: "t", Index: 2, Count: 2, PersonalityRNGSeed: 42, Password: "pw"})
	if a1.Credentials.Email != "admin1@solpraia.com.br" {
		t.Fatalf("indexed email: %s", a1.Credentials.Email)
	}
	if a2.Credentials.Email == a1.Credentials.Email {
		t.Fatal("índices diferentes devem ter e-mails diferentes")
	}
	if a1.Credentials.Password != "pw" {
		t.Fatalf("password from opts: %q", a1.Credentials.Password)
	}
}

func TestGenerateBatchRuntimeSeed(t *testing.T) {
	cat := loadTestCatalog(t)
	b1, m1, err := GenerateBatch(cat, 5, "x", 0, "pw")
	if err != nil {
		t.Fatal(err)
	}
	b2, m2, _ := GenerateBatch(cat, 5, "x", 0, "pw")
	if m1.Replayable {
		t.Fatal("seed 0 não deve ser replayable")
	}
	if m1.PersonalityRNGSeed == 0 {
		t.Fatal("batch deve ter personality seed")
	}
	// Com seed fixo, mesmo lote de personalidade
	b3, _, _ := GenerateBatch(cat, 5, "x", 99, "pw")
	b4, _, _ := GenerateBatch(cat, 5, "x", 99, "pw")
	if b3[0].Behavior.ThinkDelayMS != b4[0].Behavior.ThinkDelayMS {
		t.Fatal("mesmo -seed deve repetir jitter")
	}
	_ = b1
	_ = b2
	_ = m2
}

func TestGenerateBatchUniqueIndexedEmails(t *testing.T) {
	cat := loadTestCatalog(t)
	batch, _, err := GenerateBatch(cat, 30, "load", 0, "pw")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]struct{}{}
	for _, a := range batch {
		if _, ok := seen[a.Credentials.Email]; ok {
			t.Fatalf("dup %s", a.Credentials.Email)
		}
		seen[a.Credentials.Email] = struct{}{}
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod não encontrado")
		}
		dir = parent
	}
}