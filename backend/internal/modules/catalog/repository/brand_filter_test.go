package repository

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/yuanthio/sneakvault/backend/internal/modules/catalog/dto"
)

func TestCatalogSearchCoversAllFields(t *testing.T) {
	filter, _, err := catalogProductFilter(dto.ListProductsQuery{Search: "vr_42%"})
	if err != nil {
		t.Fatal(err)
	}
	if len(filter.where) != 2 || filter.where[0] != storefrontProductSQL {
		t.Fatalf("where=%v", filter.where)
	}
	clause := filter.where[1]
	// The OR group must stay wrapped so it cannot bypass the storefront rule.
	if !strings.HasPrefix(clause, "(") || !strings.HasSuffix(clause, "))") {
		t.Fatalf("search clause is not grouped: %s", clause)
	}
	for _, column := range []string{"p.name", "p.brand", "p.description", "pv_sku.sku"} {
		if !strings.Contains(clause, column+` ILIKE $1 ESCAPE '\'`) {
			t.Errorf("search clause misses %s: %s", column, clause)
		}
	}
	if len(filter.args) != 1 || filter.args[0] != `%vr\_42\%%` {
		t.Fatalf("args=%v", filter.args)
	}
}

func TestAdminSearchStaysOnNameAndBrand(t *testing.T) {
	filter := &productFilter{}
	filter.addSearch("runner")
	if where := filter.whereSQL(); strings.Contains(where, "description") || strings.Contains(where, "sku") {
		t.Fatalf("admin search widened: %s", where)
	}
}

func TestCatalogBrandFilter(t *testing.T) {
	injection := "x' OR 1=1 --"
	filter, order, err := catalogProductFilter(dto.ListProductsQuery{
		Search: "run", Category: "running", Brand: injection, Size: "42", Sort: "price_asc",
	})
	if err != nil {
		t.Fatal(err)
	}
	where := filter.whereSQL()
	if !strings.HasPrefix(where, storefrontProductSQL+" AND ") || strings.Contains(where, injection) {
		t.Fatalf("where=%s", where)
	}
	if !strings.Contains(where, " AND "+brandKeySQL+" = LOWER($3::text) AND ") {
		t.Fatalf("brand clause missing: %s", where)
	}
	if len(filter.args) != 4 || filter.args[2] != injection || filter.args[3] != "42" {
		t.Fatalf("args=%v", filter.args)
	}
	if !strings.HasPrefix(order, "min_price ASC") {
		t.Fatalf("order=%s", order)
	}

	empty, _, err := catalogProductFilter(dto.ListProductsQuery{})
	if err != nil || empty.whereSQL() != storefrontProductSQL || len(empty.args) != 0 {
		t.Fatalf("empty filter=%+v err=%v", empty, err)
	}
	if _, _, err := catalogProductFilter(dto.ListProductsQuery{Brand: "Vault", Sort: "brand; DROP TABLE products"}); err == nil {
		t.Fatal("expected invalid sort to be rejected")
	}
}

func TestBrandWhitespaceMatchesGoTrimSpace(t *testing.T) {
	literal := strings.TrimSuffix(strings.TrimPrefix(brandWhitespaceSQL, "E'"), "'")
	decoded, err := strconv.Unquote(`"` + literal + `"`)
	if err != nil {
		t.Fatal(err)
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if unicode.IsSpace(r) != strings.ContainsRune(decoded, r) {
			t.Errorf("whitespace mismatch for %U", r)
		}
	}
}

func TestBrandIndexMatchesFilterExpression(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "migrations", "000019_products_brand_filter_index.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(brandKeySQL, "p.brand", "brand", 1); !strings.Contains(string(raw), want) {
		t.Fatalf("migration index does not match %s", want)
	}
}
