//go:build !windows

package scan

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/config"
)

func TestGroupBySize_BasicGrouping(t *testing.T) {
	files := []FileInfo{
		{Path: "/a/file1.txt", Size: 100},
		{Path: "/b/file2.txt", Size: 100},
		{Path: "/c/file3.txt", Size: 200},
		{Path: "/d/file4.txt", Size: 200},
		{Path: "/e/file5.txt", Size: 300},
	}

	groups := GroupBySize(files)

	if len(groups) != 2 {
		t.Errorf("expected 2 groups, got %d", len(groups))
	}

	if len(groups[100]) != 2 {
		t.Errorf("expected 2 files in size-100 group, got %d", len(groups[100]))
	}

	if len(groups[200]) != 2 {
		t.Errorf("expected 2 files in size-200 group, got %d", len(groups[200]))
	}

	if _, exists := groups[300]; exists {
		t.Error("single-file group (size 300) should be eliminated")
	}
}

func TestGroupBySize_SingleFileGroupsEliminated(t *testing.T) {
	files := []FileInfo{
		{Path: "/a.txt", Size: 100},
		{Path: "/b.txt", Size: 200},
		{Path: "/c.txt", Size: 300},
	}

	groups := GroupBySize(files)

	if len(groups) != 0 {
		t.Errorf("expected 0 groups (all unique sizes), got %d", len(groups))
	}
}

func TestGroupBySize_EmptyInput(t *testing.T) {
	groups := GroupBySize(nil)

	if len(groups) != 0 {
		t.Errorf("expected 0 groups for empty input, got %d", len(groups))
	}
}

func TestGroupBySize_AllSameSize(t *testing.T) {
	files := []FileInfo{
		{Path: "/a.txt", Size: 100},
		{Path: "/b.txt", Size: 100},
		{Path: "/c.txt", Size: 100},
	}

	groups := GroupBySize(files)

	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}

	if len(groups[100]) != 3 {
		t.Errorf("expected 3 files in group, got %d", len(groups[100]))
	}
}

func TestSortDuplicateGroups_ByReclaimable(t *testing.T) {
	groups := []DuplicateGroup{
		{
			Size: 100,
			Files: []FileInfo{
				{Path: "/a.txt"},
				{Path: "/b.txt"},
			},
		},
		{
			Size: 1000,
			Files: []FileInfo{
				{Path: "/c.txt"},
				{Path: "/d.txt"},
				{Path: "/e.txt"},
			},
		},
		{
			Size: 500,
			Files: []FileInfo{
				{Path: "/f.txt"},
				{Path: "/g.txt"},
			},
		},
	}

	sorted := SortDuplicateGroups(groups)

	if sorted[0].Size != 1000 {
		t.Errorf("expected largest reclaimable first, got size %d", sorted[0].Size)
	}
	if sorted[1].Size != 500 {
		t.Errorf("expected second largest reclaimable second, got size %d", sorted[1].Size)
	}
	if sorted[2].Size != 100 {
		t.Errorf("expected smallest reclaimable last, got size %d", sorted[2].Size)
	}
}

func TestSortDuplicateGroups_FileOrderByDepth(t *testing.T) {
	groups := []DuplicateGroup{
		{
			Size: 100,
			Files: []FileInfo{
				{Path: "/a/b/c/deep.txt"},
				{Path: "/shallow.txt"},
				{Path: "/a/medium.txt"},
			},
		},
	}

	sorted := SortDuplicateGroups(groups)

	files := sorted[0].Files
	if files[0].Path != "/shallow.txt" {
		t.Errorf("expected shallowest path first, got %s", files[0].Path)
	}
	if files[1].Path != "/a/medium.txt" {
		t.Errorf("expected medium path second, got %s", files[1].Path)
	}
	if files[2].Path != "/a/b/c/deep.txt" {
		t.Errorf("expected deepest path last, got %s", files[2].Path)
	}
}

func TestSortDuplicateGroups_FileOrderByModTime(t *testing.T) {
	now := time.Now()
	groups := []DuplicateGroup{
		{
			Size: 100,
			Files: []FileInfo{
				{Path: "/new.txt", ModTime: now},
				{Path: "/old.txt", ModTime: now.Add(-24 * time.Hour)},
				{Path: "/middle.txt", ModTime: now.Add(-12 * time.Hour)},
			},
		},
	}

	sorted := SortDuplicateGroups(groups)

	files := sorted[0].Files
	if files[0].Path != "/old.txt" {
		t.Errorf("expected oldest file first, got %s", files[0].Path)
	}
}

func TestSortDuplicateGroups_FileOrderByPathLength(t *testing.T) {
	groups := []DuplicateGroup{
		{
			Size: 100,
			Files: []FileInfo{
				{Path: "/very_long_name.txt"},
				{Path: "/short.txt"},
				{Path: "/medium_name.txt"},
			},
		},
	}

	sorted := SortDuplicateGroups(groups)

	files := sorted[0].Files
	if files[0].Path != "/short.txt" {
		t.Errorf("expected shortest path first, got %s", files[0].Path)
	}
}

func TestSortDuplicateGroups_IsSuggestedKeep(t *testing.T) {
	groups := []DuplicateGroup{
		{
			Size: 100,
			Files: []FileInfo{
				{Path: "/a.txt"},
				{Path: "/b.txt"},
			},
		},
	}

	sorted := SortDuplicateGroups(groups)

	if !sorted[0].Files[0].IsSuggestedKeep {
		t.Error("first file should have IsSuggestedKeep = true")
	}
	if sorted[0].Files[1].IsSuggestedKeep {
		t.Error("second file should have IsSuggestedKeep = false")
	}
}

func TestSortDuplicateGroups_ModifiesInputInPlace(t *testing.T) {
	groups := []DuplicateGroup{
		{
			Size: 100,
			Files: []FileInfo{
				{Path: "/b.txt"},
				{Path: "/a.txt"},
			},
		},
	}

	sorted := SortDuplicateGroups(groups)

	if &sorted[0] != &groups[0] {
		t.Error("SortDuplicateGroups should return the same slice (modified in place)")
	}

	if !groups[0].Files[0].IsSuggestedKeep {
		t.Error("original slice should be modified: first file should have IsSuggestedKeep = true")
	}
}

func TestSortDuplicateGroups_Deterministic(t *testing.T) {
	groups := []DuplicateGroup{
		{
			Size: 100,
			Files: []FileInfo{
				{Path: "/zebra.txt"},
				{Path: "/apple.txt"},
				{Path: "/mango.txt"},
			},
		},
	}

	sorted1 := SortDuplicateGroups(groups)
	paths1 := make([]string, len(sorted1[0].Files))
	for i, f := range sorted1[0].Files {
		paths1[i] = f.Path
	}

	groups[0].Files[0].IsSuggestedKeep = false

	sorted2 := SortDuplicateGroups(groups)
	paths2 := make([]string, len(sorted2[0].Files))
	for i, f := range sorted2[0].Files {
		paths2[i] = f.Path
	}

	for i := range paths1 {
		if paths1[i] != paths2[i] {
			t.Errorf("sort not deterministic: %v vs %v", paths1, paths2)
			break
		}
	}
}

func TestSortDuplicateGroups_Empty(t *testing.T) {
	sorted := SortDuplicateGroups(nil)

	if sorted != nil {
		t.Errorf("expected nil for nil input, got %v", sorted)
	}
}

func TestSortDuplicateGroups_StableSort(t *testing.T) {
	now := time.Now()
	groups := []DuplicateGroup{
		{
			Size: 100,
			Files: []FileInfo{
				{Path: "/a.txt", ModTime: now},
				{Path: "/b.txt", ModTime: now},
				{Path: "/c.txt", ModTime: now},
			},
		},
	}

	for i := 0; i < 10; i++ {
		sorted := SortDuplicateGroups(groups)
		paths := make([]string, len(sorted[0].Files))
		for j, f := range sorted[0].Files {
			paths[j] = f.Path
		}

		sort.Strings(paths)

		expected := []string{"/a.txt", "/b.txt", "/c.txt"}
		for j := range paths {
			if paths[j] != expected[j] {
				t.Errorf("iteration %d: expected %v, got %v", i, expected, paths)
				break
			}
		}

		groups[0].Files[0].IsSuggestedKeep = false
		groups[0].Files[1].IsSuggestedKeep = false
		groups[0].Files[2].IsSuggestedKeep = false
	}
}

func TestPathDepth(t *testing.T) {
	tests := []struct {
		path     string
		expected int
	}{
		{"/file.txt", 1},
		{"/a/file.txt", 2},
		{"/a/b/c/file.txt", 4},
		{"file.txt", 0},
		{"/", 1},
	}

	for _, tc := range tests {
		got := pathDepth(tc.path)
		if got != tc.expected {
			t.Errorf("pathDepth(%q) = %d, want %d", tc.path, got, tc.expected)
		}
	}
}

func TestPathDepth_NormalizesPath(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected int
	}{
		{"trailing slash", "/a/b/c/", 3},
		{"double slashes", "/a//b//c", 3},
		{"dot segments", "/a/./b/../c/file.txt", 3},
		{"multiple trailing slashes", "/a/b///", 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := pathDepth(tc.path)
			if got != tc.expected {
				t.Errorf("pathDepth(%q) = %d, want %d", tc.path, got, tc.expected)
			}
		})
	}
}

func TestEffectiveWorkers(t *testing.T) {
	workers := effectiveWorkers()

	if workers < 1 {
		t.Errorf("expected at least 1 worker, got %d", workers)
	}

	if workers > 4 {
		t.Errorf("expected at most 4 workers, got %d", workers)
	}
}

func mockPartialHasher(results map[string]uint64, errs map[string]error) PartialHasher {
	return func(ctx context.Context, path string) (uint64, error) {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if err, ok := errs[path]; ok {
			return 0, err
		}
		if h, ok := results[path]; ok {
			return h, nil
		}
		return 0, errors.New("path not found in mock")
	}
}

func mockFullHasher(results map[string][32]byte, errs map[string]error) FullHasher {
	return func(ctx context.Context, path string) ([32]byte, error) {
		if err := ctx.Err(); err != nil {
			return [32]byte{}, err
		}
		if err, ok := errs[path]; ok {
			return [32]byte{}, err
		}
		if h, ok := results[path]; ok {
			return h, nil
		}
		return [32]byte{}, errors.New("path not found in mock")
	}
}

func mockSmallFileHasher(partialResults map[string]uint64, fullResults map[string][32]byte, errs map[string]error) SmallFileHasher {
	return func(ctx context.Context, path string) (uint64, [32]byte, error) {
		if err := ctx.Err(); err != nil {
			return 0, [32]byte{}, err
		}
		if err, ok := errs[path]; ok {
			return 0, [32]byte{}, err
		}
		partial, pok := partialResults[path]
		full, fok := fullResults[path]
		if pok && fok {
			return partial, full, nil
		}
		return 0, [32]byte{}, errors.New("path not found in mock")
	}
}

func TestGroupByPartialHash_WithMockHashers(t *testing.T) {
	files := []FileInfo{
		{Path: "/a.txt", Size: 16 * 1024},
		{Path: "/b.txt", Size: 16 * 1024},
		{Path: "/c.txt", Size: 16 * 1024},
	}

	partialResults := map[string]uint64{
		"/a.txt": 12345,
		"/b.txt": 12345,
		"/c.txt": 67890,
	}

	hashers := Hashers{
		PartialHash: mockPartialHasher(partialResults, nil),
		FullHash:    mockFullHasher(nil, nil),
	}

	groups, errs := GroupByPartialHashWithHashers(context.Background(), files, 2, nil, hashers)

	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}

	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}

	if len(groups[12345]) != 2 {
		t.Errorf("expected 2 files in group, got %d", len(groups[12345]))
	}
}

func TestGroupByPartialHash_SmallFilesWithMock(t *testing.T) {
	files := []FileInfo{
		{Path: "/small1.txt", Size: 100},
		{Path: "/small2.txt", Size: 100},
	}

	partialResults := map[string]uint64{
		"/small1.txt": 12345,
		"/small2.txt": 12345,
	}

	fullResults := map[string][32]byte{
		"/small1.txt": {1, 2, 3},
		"/small2.txt": {1, 2, 3},
	}

	hashers := Hashers{
		PartialHash:   mockPartialHasher(partialResults, nil),
		FullHash:      mockFullHasher(fullResults, nil),
		SmallFileHash: mockSmallFileHasher(partialResults, fullResults, nil),
	}

	groups, errs := GroupByPartialHashWithHashers(context.Background(), files, 2, nil, hashers)

	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}

	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}

	for _, g := range groups {
		for _, f := range g {
			if f.FullHash == [32]byte{} {
				t.Error("small files should have FullHash set")
			}
		}
	}
}

func TestGroupByPartialHash_SmallFilesWithoutSmallFileHasher(t *testing.T) {
	files := []FileInfo{
		{Path: "/small1.txt", Size: 100},
		{Path: "/small2.txt", Size: 100},
	}

	partialResults := map[string]uint64{
		"/small1.txt": 12345,
		"/small2.txt": 12345,
	}

	fullResults := map[string][32]byte{
		"/small1.txt": {1, 2, 3},
		"/small2.txt": {1, 2, 3},
	}

	hashers := Hashers{
		PartialHash:   mockPartialHasher(partialResults, nil),
		FullHash:      mockFullHasher(fullResults, nil),
		SmallFileHash: nil,
	}

	groups, errs := GroupByPartialHashWithHashers(context.Background(), files, 2, nil, hashers)

	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}

	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}

	for _, g := range groups {
		for _, f := range g {
			if f.FullHash == [32]byte{} {
				t.Error("small files should have FullHash set")
			}
		}
	}
}

func TestGroupByPartialHash_LargeFilesWithMock(t *testing.T) {
	files := []FileInfo{
		{Path: "/large1.bin", Size: 16 * 1024},
		{Path: "/large2.bin", Size: 16 * 1024},
	}

	partialResults := map[string]uint64{
		"/large1.bin": 12345,
		"/large2.bin": 12345,
	}

	hashers := Hashers{
		PartialHash: mockPartialHasher(partialResults, nil),
		FullHash:    mockFullHasher(nil, nil),
	}

	groups, errs := GroupByPartialHashWithHashers(context.Background(), files, 2, nil, hashers)

	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}

	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}

	for _, g := range groups {
		for _, f := range g {
			if f.FullHash != [32]byte{} {
				t.Error("large files should NOT have FullHash in partial hash stage")
			}
		}
	}
}

func TestGroupByPartialHash_MixedSmallAndLargeFiles(t *testing.T) {
	smallSize := int64(PartialHashThreshold - 1)
	largeSize := int64(PartialHashThreshold + 1)
	boundarySize := int64(PartialHashThreshold)

	files := []FileInfo{
		{Path: "/small.txt", Size: smallSize},
		{Path: "/large.txt", Size: largeSize},
		{Path: "/boundary.txt", Size: boundarySize},
		{Path: "/small2.txt", Size: smallSize},
		{Path: "/large2.txt", Size: largeSize},
		{Path: "/boundary2.txt", Size: boundarySize},
	}

	partialResults := map[string]uint64{
		"/small.txt":     11111,
		"/small2.txt":    11111,
		"/large.txt":     22222,
		"/large2.txt":    22222,
		"/boundary.txt":  33333,
		"/boundary2.txt": 33333,
	}

	fullResults := map[string][32]byte{
		"/small.txt":  {1, 1, 1},
		"/small2.txt": {1, 1, 1},
	}

	hashers := Hashers{
		PartialHash:   mockPartialHasher(partialResults, nil),
		FullHash:      mockFullHasher(fullResults, nil),
		SmallFileHash: mockSmallFileHasher(partialResults, fullResults, nil),
	}

	groups, errs := GroupByPartialHashWithHashers(context.Background(), files, 4, nil, hashers)

	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}

	if len(groups) != 3 {
		t.Errorf("expected 3 groups (small, large, boundary), got %d", len(groups))
	}

	for hash, g := range groups {
		for _, f := range g {
			isSmall := f.Size < PartialHashThreshold
			if isSmall && f.FullHash == [32]byte{} {
				t.Errorf("small file %s (hash %d) should have FullHash set", f.Path, hash)
			}
			if !isSmall && f.FullHash != [32]byte{} {
				t.Errorf("large/boundary file %s (hash %d) should NOT have FullHash set", f.Path, hash)
			}
		}
	}
}

func TestGroupByPartialHash_FilesAt8KBBoundary(t *testing.T) {
	justUnder := int64(PartialHashThreshold - 1)
	exactly := int64(PartialHashThreshold)
	justOver := int64(PartialHashThreshold + 1)

	files := []FileInfo{
		{Path: "/under1.txt", Size: justUnder},
		{Path: "/under2.txt", Size: justUnder},
		{Path: "/exact1.txt", Size: exactly},
		{Path: "/exact2.txt", Size: exactly},
		{Path: "/over1.txt", Size: justOver},
		{Path: "/over2.txt", Size: justOver},
	}

	partialResults := map[string]uint64{
		"/under1.txt": 111,
		"/under2.txt": 111,
		"/exact1.txt": 222,
		"/exact2.txt": 222,
		"/over1.txt":  333,
		"/over2.txt":  333,
	}

	fullResults := map[string][32]byte{
		"/under1.txt": {1},
		"/under2.txt": {1},
	}

	hashers := Hashers{
		PartialHash:   mockPartialHasher(partialResults, nil),
		FullHash:      mockFullHasher(fullResults, nil),
		SmallFileHash: mockSmallFileHasher(partialResults, fullResults, nil),
	}

	groups, errs := GroupByPartialHashWithHashers(context.Background(), files, 2, nil, hashers)

	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}

	if len(groups) != 3 {
		t.Errorf("expected 3 groups, got %d", len(groups))
	}

	for hash, g := range groups {
		for _, f := range g {
			if f.Size < PartialHashThreshold {
				if f.FullHash == [32]byte{} {
					t.Errorf("file %s (size %d, hash %d) under threshold should have FullHash", f.Path, f.Size, hash)
				}
			} else {
				if f.FullHash != [32]byte{} {
					t.Errorf("file %s (size %d, hash %d) at/over threshold should NOT have FullHash", f.Path, f.Size, hash)
				}
			}
		}
	}
}

func TestGroupByPartialHash_ErrorHandling(t *testing.T) {
	files := []FileInfo{
		{Path: "/error.txt", Size: 16 * 1024},
	}

	hashers := Hashers{
		PartialHash: mockPartialHasher(nil, map[string]error{"/error.txt": errors.New("test error")}),
		FullHash:    mockFullHasher(nil, nil),
	}

	groups, errs := GroupByPartialHashWithHashers(context.Background(), files, 2, nil, hashers)

	if len(errs) != 1 {
		t.Errorf("expected 1 error, got %d", len(errs))
	}

	if len(groups) != 0 {
		t.Errorf("expected 0 groups, got %d", len(groups))
	}
}

func TestGroupByPartialHash_ContextCancellation(t *testing.T) {
	files := []FileInfo{
		{Path: "/a.txt", Size: 16 * 1024},
		{Path: "/b.txt", Size: 16 * 1024},
	}

	hashers := Hashers{
		PartialHash: mockPartialHasher(map[string]uint64{"/a.txt": 1, "/b.txt": 2}, nil),
		FullHash:    mockFullHasher(nil, nil),
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, _ = GroupByPartialHashWithHashers(ctx, files, 2, nil, hashers)
}

func TestGroupByFullHash_WithMockHashers(t *testing.T) {
	files := []FileInfo{
		{Path: "/a.txt", Size: 100},
		{Path: "/b.txt", Size: 100},
		{Path: "/c.txt", Size: 100},
	}

	fullResults := map[string][32]byte{
		"/a.txt": {1, 2, 3},
		"/b.txt": {1, 2, 3},
		"/c.txt": {4, 5, 6},
	}

	hashers := Hashers{
		PartialHash: mockPartialHasher(nil, nil),
		FullHash:    mockFullHasher(fullResults, nil),
	}

	groups, errs := GroupByFullHashWithHashers(context.Background(), files, 2, nil, hashers)

	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}

	if len(groups) != 1 {
		t.Errorf("expected 1 group, got %d", len(groups))
	}

	if len(groups) > 0 && len(groups[0].Files) != 2 {
		t.Errorf("expected 2 files in group, got %d", len(groups[0].Files))
	}
}

func TestGroupByFullHash_PrecomputedHashes(t *testing.T) {
	hash1 := [32]byte{1, 2, 3}
	hash2 := [32]byte{4, 5, 6}

	files := []FileInfo{
		{Path: "/a.txt", Size: 100, FullHash: hash1},
		{Path: "/b.txt", Size: 100, FullHash: hash1},
		{Path: "/c.txt", Size: 100, FullHash: hash2},
	}

	hashers := Hashers{
		PartialHash: mockPartialHasher(nil, nil),
		FullHash:    mockFullHasher(nil, nil),
	}

	groups, errs := GroupByFullHashWithHashers(context.Background(), files, 2, nil, hashers)

	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}

	if len(groups) != 1 {
		t.Errorf("expected 1 group (hash1), got %d", len(groups))
	}

	if len(groups) > 0 && len(groups[0].Files) != 2 {
		t.Errorf("expected 2 files in group, got %d", len(groups[0].Files))
	}
}

func TestGroupByFullHash_ErrorCollection(t *testing.T) {
	files := []FileInfo{
		{Path: "/error1.txt", Size: 100},
		{Path: "/error2.txt", Size: 100},
	}

	hashers := Hashers{
		PartialHash: mockPartialHasher(nil, nil),
		FullHash: mockFullHasher(nil, map[string]error{
			"/error1.txt": errors.New("error 1"),
			"/error2.txt": errors.New("error 2"),
		}),
	}

	groups, errs := GroupByFullHashWithHashers(context.Background(), files, 2, nil, hashers)

	if len(errs) != 2 {
		t.Errorf("expected 2 errors, got %d", len(errs))
	}

	if len(groups) != 0 {
		t.Errorf("expected 0 groups, got %d", len(groups))
	}
}

func TestGroupByFullHash_ContextCancellation(t *testing.T) {
	files := []FileInfo{
		{Path: "/a.txt", Size: 100},
		{Path: "/b.txt", Size: 100},
	}

	hashers := Hashers{
		PartialHash: mockPartialHasher(nil, nil),
		FullHash:    mockFullHasher(map[string][32]byte{"/a.txt": {1}, "/b.txt": {2}}, nil),
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, _ = GroupByFullHashWithHashers(ctx, files, 2, nil, hashers)
}

func TestErrorCollector_MaxErrors(t *testing.T) {
	ec := newErrorCollector()

	for i := 0; i < maxErrors+100; i++ {
		ec.add(ScanError{Path: fmt.Sprintf("/file%d.txt", i)})
	}

	result := ec.result()
	if len(result) != maxErrors {
		t.Errorf("expected %d errors (max), got %d", maxErrors, len(result))
	}

	if ec.dropped != 100 {
		t.Errorf("expected 100 dropped errors, got %d", ec.dropped)
	}
}

func TestAppendErrorsWithLimit(t *testing.T) {
	existing := make([]ScanError, maxErrors-5)
	for i := range existing {
		existing[i] = ScanError{Path: fmt.Sprintf("/existing%d.txt", i)}
	}

	new := make([]ScanError, 10)
	for i := range new {
		new[i] = ScanError{Path: fmt.Sprintf("/new%d.txt", i)}
	}

	result := appendErrorsWithLimit(existing, new)

	if len(result) != maxErrors {
		t.Errorf("expected %d errors, got %d", maxErrors, len(result))
	}

	alreadyFull := make([]ScanError, maxErrors)
	result2 := appendErrorsWithLimit(alreadyFull, new)
	if len(result2) != maxErrors {
		t.Errorf("expected %d errors when already full, got %d", maxErrors, len(result2))
	}
}

func TestScanWithHashers_Integration(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFileWithContent(t, filepath.Join(tmpDir, "dup1_a.txt"), []byte("duplicate1"))
	createTestFileWithContent(t, filepath.Join(tmpDir, "dup1_b.txt"), []byte("duplicate1"))
	createTestFileWithContent(t, filepath.Join(tmpDir, "unique.txt"), []byte("unique content"))

	subdir := filepath.Join(tmpDir, "subdir")
	if err := os.MkdirAll(subdir, 0755); err != nil {
		t.Fatal(err)
	}
	createTestFileWithContent(t, filepath.Join(subdir, "dup2_a.txt"), []byte("duplicate2"))
	createTestFileWithContent(t, filepath.Join(subdir, "dup2_b.txt"), []byte("duplicate2"))
	createTestFileWithContent(t, filepath.Join(subdir, "dup2_c.txt"), []byte("duplicate2"))

	partialResults := map[string]uint64{}
	fullResults := map[string][32]byte{}

	entries, _ := os.ReadDir(tmpDir)
	for _, e := range entries {
		if e.IsDir() {
			subEntries, _ := os.ReadDir(filepath.Join(tmpDir, e.Name()))
			for _, se := range subEntries {
				path := filepath.Join(tmpDir, e.Name(), se.Name())
				content, _ := os.ReadFile(path)
				partialResults[path] = simpleHash(content)
				fullResults[path] = simpleFullHash(content)
			}
		} else {
			path := filepath.Join(tmpDir, e.Name())
			content, _ := os.ReadFile(path)
			partialResults[path] = simpleHash(content)
			fullResults[path] = simpleFullHash(content)
		}
	}

	hashers := Hashers{
		PartialHash:   mockPartialHasher(partialResults, nil),
		FullHash:      mockFullHasher(fullResults, nil),
		SmallFileHash: mockSmallFileHasher(partialResults, fullResults, nil),
	}

	cfg := config.DefaultConfig()
	cfg.MinSize = "1B"

	result, err := ScanWithHashers(context.Background(), cfg, []string{tmpDir}, nil, hashers)

	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if result.TotalFiles != 6 {
		t.Errorf("expected 6 total files, got %d", result.TotalFiles)
	}

	if len(result.Groups) != 2 {
		t.Errorf("expected 2 duplicate groups, got %d", len(result.Groups))
	}

	for _, g := range result.Groups {
		if !g.Files[0].IsSuggestedKeep {
			t.Error("first file in each group should be suggested keep")
		}
	}
}

func TestScanWithHashers_NoDuplicates(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFileWithContent(t, filepath.Join(tmpDir, "file1.txt"), []byte("content1"))
	createTestFileWithContent(t, filepath.Join(tmpDir, "file2.txt"), []byte("content2"))
	createTestFileWithContent(t, filepath.Join(tmpDir, "file3.txt"), []byte("content3"))

	partialResults := map[string]uint64{}
	fullResults := map[string][32]byte{}

	entries, _ := os.ReadDir(tmpDir)
	for _, e := range entries {
		path := filepath.Join(tmpDir, e.Name())
		content, _ := os.ReadFile(path)
		partialResults[path] = simpleHash(content)
		fullResults[path] = simpleFullHash(content)
	}

	hashers := Hashers{
		PartialHash:   mockPartialHasher(partialResults, nil),
		FullHash:      mockFullHasher(fullResults, nil),
		SmallFileHash: mockSmallFileHasher(partialResults, fullResults, nil),
	}

	cfg := config.DefaultConfig()
	cfg.MinSize = "1B"

	result, err := ScanWithHashers(context.Background(), cfg, []string{tmpDir}, nil, hashers)

	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if len(result.Groups) != 0 {
		t.Errorf("expected 0 duplicate groups, got %d", len(result.Groups))
	}
}

func TestScanWithHashers_ContextCancellation(t *testing.T) {
	tmpDir := t.TempDir()

	for i := 0; i < 10; i++ {
		createTestFileWithContent(t, filepath.Join(tmpDir, fmt.Sprintf("file%d.txt", i)), []byte("content"))
	}

	hashers := Hashers{
		PartialHash: mockPartialHasher(nil, nil),
		FullHash:    mockFullHasher(nil, nil),
	}

	cfg := config.DefaultConfig()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := ScanWithHashers(ctx, cfg, []string{tmpDir}, nil, hashers)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestScanWithHashers_EmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	hashers := Hashers{
		PartialHash: mockPartialHasher(nil, nil),
		FullHash:    mockFullHasher(nil, nil),
	}

	cfg := config.DefaultConfig()

	result, err := ScanWithHashers(context.Background(), cfg, []string{tmpDir}, nil, hashers)

	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if result.TotalFiles != 0 {
		t.Errorf("expected 0 files, got %d", result.TotalFiles)
	}

	if len(result.Groups) != 0 {
		t.Errorf("expected 0 groups, got %d", len(result.Groups))
	}
}

func TestScanWithHashers_DurationTracking(t *testing.T) {
	tmpDir := t.TempDir()

	createTestFileWithContent(t, filepath.Join(tmpDir, "file.txt"), []byte("content"))

	partialResults := map[string]uint64{filepath.Join(tmpDir, "file.txt"): 12345}
	fullResults := map[string][32]byte{filepath.Join(tmpDir, "file.txt"): {1}}

	hashers := Hashers{
		PartialHash:   mockPartialHasher(partialResults, nil),
		FullHash:      mockFullHasher(fullResults, nil),
		SmallFileHash: mockSmallFileHasher(partialResults, fullResults, nil),
	}

	cfg := config.DefaultConfig()
	cfg.MinSize = "1B"

	result, err := ScanWithHashers(context.Background(), cfg, []string{tmpDir}, nil, hashers)

	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	if result.Duration <= 0 {
		t.Error("expected positive duration")
	}
}

func TestScanWithHashers_ErrorCollection(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission test not reliable on Windows")
	}
	if os.Getuid() == 0 {
		t.Skip("test requires non-root user")
	}

	tmpDir := t.TempDir()

	createTestFileWithContent(t, filepath.Join(tmpDir, "readable.txt"), []byte("content"))

	unreadableDir := filepath.Join(tmpDir, "unreadable")
	if err := os.MkdirAll(unreadableDir, 0755); err != nil {
		t.Fatal(err)
	}
	createTestFileWithContent(t, filepath.Join(unreadableDir, "hidden.txt"), []byte("hidden"))
	if err := os.Chmod(unreadableDir, 0000); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(unreadableDir, 0755) }()

	partialResults := map[string]uint64{filepath.Join(tmpDir, "readable.txt"): 12345}
	fullResults := map[string][32]byte{filepath.Join(tmpDir, "readable.txt"): {1}}

	hashers := Hashers{
		PartialHash:   mockPartialHasher(partialResults, nil),
		FullHash:      mockFullHasher(fullResults, nil),
		SmallFileHash: mockSmallFileHasher(partialResults, fullResults, nil),
	}

	cfg := config.DefaultConfig()
	cfg.MinSize = "1B"

	result, err := ScanWithHashers(context.Background(), cfg, []string{tmpDir}, nil, hashers)

	if err != nil {
		t.Fatalf("Scan should not fail on permission error: %v", err)
	}

	if len(result.Errors) == 0 {
		t.Error("expected errors for unreadable directory")
	}
}

func createTestFileWithContent(t *testing.T, path string, content []byte) {
	t.Helper()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("failed to create directory %s: %v", dir, err)
	}
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("failed to create file %s: %v", path, err)
	}
}

func simpleHash(content []byte) uint64 {
	var h uint64
	for _, b := range content {
		h = h*31 + uint64(b)
	}
	return h
}

func simpleFullHash(content []byte) [32]byte {
	var h [32]byte
	for i, b := range content {
		h[i%32] ^= b
	}
	return h
}

func BenchmarkGroupBySize(b *testing.B) {
	files := make([]FileInfo, 10000)
	for i := range files {
		files[i] = FileInfo{
			Path: fmt.Sprintf("/path/to/file%d", i),
			Size: int64(i % 100),
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		GroupBySize(files)
	}
}

func BenchmarkSortDuplicateGroups(b *testing.B) {
	groups := make([]DuplicateGroup, 100)
	for i := range groups {
		files := make([]FileInfo, 10)
		for j := range files {
			files[j] = FileInfo{
				Path:    fmt.Sprintf("/path/to/file%d_%d", i, j),
				Size:    int64((i + 1) * 1000),
				ModTime: time.Now().Add(-time.Duration(j) * time.Hour),
			}
		}
		groups[i] = DuplicateGroup{
			Size:  int64((i + 1) * 1000),
			Files: files,
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := range groups {
			for k := range groups[j].Files {
				groups[j].Files[k].IsSuggestedKeep = false
			}
		}
		SortDuplicateGroups(groups)
	}
}
