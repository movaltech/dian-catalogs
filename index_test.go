package catalogs

import (
	"os"
	"regexp"
	"sync"
	"testing"
)

// TestVersionMatchesChangelog keeps index.json's version in step with the latest release of the
// CHANGELOG, so Version never reports an older one.
func TestVersionMatchesChangelog(t *testing.T) {
	changelog, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+)\] - (\d{4}-\d{2}-\d{2})`).FindSubmatch(changelog)
	if m == nil {
		t.Fatal("no release in CHANGELOG.md")
	}
	version, updated := Version()
	if version != string(m[1]) || updated != string(m[2]) {
		t.Errorf("index.json says %s of %s; the CHANGELOG's latest release is %s of %s", version, updated, m[1], m[2])
	}
}

func TestCatalogSource(t *testing.T) {
	s, ok := CatalogSource(UnitMeasures)
	if !ok || s.Document == "" || s.Reference != "tabla 13.3.6" {
		t.Errorf("CatalogSource(UnitMeasures) = %+v, %v", s, ok)
	}
	if _, ok := CatalogSource("nope"); ok {
		t.Error("CatalogSource of an unknown catalog: ok")
	}
	loadIndex()
	for _, c := range index.Catalogs {
		if c.Source != nil && c.Source.Document == "" {
			t.Errorf("catalog %q: a source without a document", c.ID)
		}
	}
}

// TestAllReturnsACopy checks that changing what All returns does not change the catalog.
func TestAllReturnsACopy(t *testing.T) {
	first := All(Departments)
	first[0].Name = "CHANGED"
	first = append(first[:0], first[1:]...)
	again := All(Departments)
	if again[0].Name == "CHANGED" || len(again) != len(All(Departments)) {
		t.Fatal("All shares its slice with the catalog")
	}
	if e, _ := Get(Departments, again[0].Code); e.Name == "CHANGED" {
		t.Fatal("Get sees a change made to All's slice")
	}
}

// TestConcurrentFirstUse loads catalogs from many goroutines at once, as a server's first
// requests do; go test -race checks it.
func TestConcurrentFirstUse(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, id := range CatalogIDs() {
				_ = All(id)
				_, _ = Get(id, "01")
				_, _ = CatalogSource(id)
			}
		}()
	}
	wg.Wait()
}
