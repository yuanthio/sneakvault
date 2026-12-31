package repository

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestLikeContainsPatternEscapesWildcards(t *testing.T) {
	cases := map[string]string{
		"runner": "%runner%",
		"50%":    `%50\%%`,
		"a_b":    `%a\_b%`,
		`a\b`:    `%a\\b%`,
	}
	for in, want := range cases {
		if got := likeContainsPattern(in); got != want {
			t.Errorf("likeContainsPattern(%q)=%q want %q", in, got, want)
		}
	}
}

func TestProductFilterBindsValues(t *testing.T) {
	filter := &productFilter{}
	filter.addSearch("")
	filter.addCategory("")
	if filter.whereSQL() != "TRUE" || len(filter.args) != 0 {
		t.Fatalf("empty filter=%q args=%v", filter.whereSQL(), filter.args)
	}

	injection := "x' OR 1=1 --"
	filter.addSearch(injection)
	filter.addCategory("Running")
	id := uuid.New()
	filter.addCategory(id.String())

	where := filter.whereSQL()
	if strings.Contains(where, injection) || !strings.Contains(where, "c.slug = $2") || !strings.Contains(where, "p.category_id = $3") {
		t.Fatalf("where=%q", where)
	}
	if filter.args[1] != "running" || filter.args[2] != id {
		t.Fatalf("args=%v", filter.args)
	}
}
