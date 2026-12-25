package entity

import (
	"strings"
	"testing"
)

func TestValidRatingAcceptsOneToFive(t *testing.T) {
	for rating := MinRating; rating <= MaxRating; rating++ {
		if !ValidRating(rating) {
			t.Fatalf("expected rating %d to be valid", rating)
		}
	}
	if ValidRating(0) || ValidRating(6) {
		t.Fatal("expected ratings outside 1-5 to be rejected")
	}
}

func TestValidCommentAllowsEmptyAndRejectsOverLimit(t *testing.T) {
	if !ValidComment("  ") {
		t.Fatal("expected blank comment to be allowed")
	}
	if !ValidComment(strings.Repeat("a", MaxCommentLen)) {
		t.Fatal("expected 500-character comment to be allowed")
	}
	if ValidComment(strings.Repeat("a", MaxCommentLen+1)) {
		t.Fatal("expected comment longer than 500 characters to be rejected")
	}
}
