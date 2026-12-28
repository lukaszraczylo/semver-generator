package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func commitAt(hash string, minute int, parents ...string) CommitDetails {
	return CommitDetails{Hash: hash, Message: hash, Timestamp: time.Unix(int64(minute*60), 0), Parents: parents}
}

func hashes(commits []CommitDetails) []string {
	out := []string{}
	for _, c := range commits {
		out = append(out, c.Hash)
	}
	return out
}

func TestParentsFirst(t *testing.T) {
	// The child has an older date than its parent, as after a rebase.
	rebased := []CommitDetails{commitAt("c", 5, "b"), commitAt("b", 60, "a"), commitAt("a", 1)}
	assert.Equal(t, []string{"a", "b", "c"}, hashes(parentsFirst(rebased)))

	merged := []CommitDetails{commitAt("m", 40, "b", "side"), commitAt("b", 30, "a"), commitAt("side", 10, "a"), commitAt("a", 1)}
	assert.Equal(t, []string{"a", "side", "b", "m"}, hashes(parentsFirst(merged)))

	assert.Empty(t, parentsFirst(nil))
}

func TestPendingSince(t *testing.T) {
	merged := parentsFirst([]CommitDetails{
		commitAt("m", 40, "tag", "side"), commitAt("tag", 30, "a"), commitAt("side", 10, "a"), commitAt("a", 1),
	})
	// "side" is older than the tag but the tag does not contain it.
	assert.Equal(t, []string{"side", "m"}, hashes(pendingSince(merged, 2)))
	assert.Empty(t, pendingSince(merged[:1], 0))
}

func TestVersionCountsCommitDatedBeforeItsTaggedParent(t *testing.T) {
	commits := parentsFirst([]CommitDetails{commitAt("fix", 5, "tagged"), commitAt("tagged", 60, "a"), commitAt("a", 1)})
	wording := Wording{Patch: []string{"^fix$"}}
	matcher, err := NewKeywordMatcher(MatchingRegex, wording)
	assert.NoError(t, err)
	got := CalculateSemver(commits, []TagDetails{{Name: "v0.47.7", Hash: "tagged"}},
		wording, matcher, nil, SemVer{}, true, true, nil)
	assert.Equal(t, "0.47.8", FormatSemver(got))
}
