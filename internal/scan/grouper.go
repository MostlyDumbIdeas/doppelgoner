package scan

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/MostlyDumbIdeas/doppelgoner/internal/config"
)

const (
	PartialHashThreshold = 8 * 1024
	progressInterval     = 100 * time.Millisecond
	maxErrors            = 1000
)

type PartialHasher func(ctx context.Context, path string) (uint64, error)
type FullHasher func(ctx context.Context, path string) ([32]byte, error)
type SmallFileHasher func(ctx context.Context, path string) (partialHash uint64, fullHash [32]byte, err error)

type Hashers struct {
	PartialHash   PartialHasher
	FullHash      FullHasher
	SmallFileHash SmallFileHasher
}

var DefaultHashers Hashers

func SetDefaultHashers(hashers Hashers) {
	DefaultHashers = hashers
}

func GroupBySize(files []FileInfo) map[int64][]FileInfo {
	groups := make(map[int64][]FileInfo)
	for _, f := range files {
		groups[f.Size] = append(groups[f.Size], f)
	}

	for size, group := range groups {
		if len(group) < 2 {
			delete(groups, size)
		}
	}

	return groups
}

type errorCollector struct {
	mu      sync.Mutex
	errors  []ScanError
	dropped int64
}

func newErrorCollector() *errorCollector {
	return &errorCollector{
		errors: make([]ScanError, 0, 64),
	}
}

func (ec *errorCollector) add(err ScanError) {
	ec.mu.Lock()
	defer ec.mu.Unlock()

	if len(ec.errors) < maxErrors {
		ec.errors = append(ec.errors, err)
	} else {
		ec.dropped++
	}
}

func (ec *errorCollector) result() []ScanError {
	ec.mu.Lock()
	defer ec.mu.Unlock()
	return ec.errors
}

func GroupByPartialHash(ctx context.Context, group []FileInfo, workers int, progress chan<- ScanProgress) (map[uint64][]FileInfo, []ScanError) {
	return GroupByPartialHashWithHashers(ctx, group, workers, progress, DefaultHashers)
}

func GroupByPartialHashWithHashers(ctx context.Context, group []FileInfo, workers int, progress chan<- ScanProgress, hashers Hashers) (map[uint64][]FileInfo, []ScanError) {
	if workers <= 0 {
		workers = effectiveWorkers()
	}

	type workItem struct {
		file    FileInfo
		isSmall bool
	}

	work := make(chan workItem, len(group))
	for _, f := range group {
		work <- workItem{file: f, isSmall: f.Size < PartialHashThreshold}
	}
	close(work)

	type result struct {
		file        FileInfo
		partialHash uint64
		fullHash    [32]byte
	}

	results := make(chan result, workers*2)
	errCollector := newErrorCollector()

	var processed atomic.Int64
	var lastProgressTime atomic.Int64
	lastProgressTime.Store(time.Now().UnixNano())

	sendProgress := func() {
		if progress == nil {
			return
		}
		now := time.Now().UnixNano()
		last := lastProgressTime.Load()
		if time.Duration(now-last) >= progressInterval {
			if lastProgressTime.CompareAndSwap(last, now) {
				select {
				case progress <- ScanProgress{
					Phase:          PhasePartialHash,
					FilesScanned:   int(processed.Load()),
					CandidateFiles: len(group),
				}:
				default:
				}
			}
		}
	}

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case item, ok := <-work:
					if !ok {
						return
					}

					if item.isSmall {
						if hashers.SmallFileHash != nil {
							partialHash, fullHash, err := hashers.SmallFileHash(ctx, item.file.Path)
							if err != nil {
								errCollector.add(wrapHashError(item.file.Path, err))
							} else {
								results <- result{file: item.file, partialHash: partialHash, fullHash: fullHash}
							}
						} else {
							fullHash, err := hashers.FullHash(ctx, item.file.Path)
							if err != nil {
								errCollector.add(wrapHashError(item.file.Path, err))
							} else {
								partialHash, err := hashers.PartialHash(ctx, item.file.Path)
								if err != nil {
									errCollector.add(wrapHashError(item.file.Path, err))
								} else {
									results <- result{file: item.file, partialHash: partialHash, fullHash: fullHash}
								}
							}
						}
					} else {
						partialHash, err := hashers.PartialHash(ctx, item.file.Path)
						if err != nil {
							errCollector.add(wrapHashError(item.file.Path, err))
						} else {
							results <- result{file: item.file, partialHash: partialHash}
						}
					}

					processed.Add(1)
					sendProgress()
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	groupedResults := make(map[uint64][]FileInfo)
	for r := range results {
		f := r.file
		f.PartialHash = r.partialHash
		f.FullHash = r.fullHash
		groupedResults[r.partialHash] = append(groupedResults[r.partialHash], f)
	}

	for h, g := range groupedResults {
		if len(g) < 2 {
			delete(groupedResults, h)
		}
	}

	return groupedResults, errCollector.result()
}

func GroupByFullHash(ctx context.Context, candidates []FileInfo, workers int, progress chan<- ScanProgress) ([]DuplicateGroup, []ScanError) {
	return GroupByFullHashWithHashers(ctx, candidates, workers, progress, DefaultHashers)
}

func GroupByFullHashWithHashers(ctx context.Context, candidates []FileInfo, workers int, progress chan<- ScanProgress, hashers Hashers) ([]DuplicateGroup, []ScanError) {
	if workers <= 0 {
		workers = effectiveWorkers()
	}

	var needsHashing []FileInfo
	preComputed := make(map[[32]byte][]FileInfo)
	var preComputedCount int

	for _, f := range candidates {
		if f.FullHash != [32]byte{} {
			preComputed[f.FullHash] = append(preComputed[f.FullHash], f)
			preComputedCount++
		} else {
			needsHashing = append(needsHashing, f)
		}
	}

	errCollector := newErrorCollector()

	type workItem struct {
		file  FileInfo
		index int
	}

	work := make(chan workItem, len(needsHashing))
	for i, f := range needsHashing {
		work <- workItem{file: f, index: i}
	}
	close(work)

	type result struct {
		file     FileInfo
		fullHash [32]byte
	}

	results := make(chan result, workers*2)
	var wg sync.WaitGroup
	var processed atomic.Int64
	var lastProgressTime atomic.Int64
	lastProgressTime.Store(time.Now().UnixNano())

	sendProgress := func() {
		if progress == nil {
			return
		}
		now := time.Now().UnixNano()
		last := lastProgressTime.Load()
		if time.Duration(now-last) >= progressInterval {
			if lastProgressTime.CompareAndSwap(last, now) {
				select {
				case progress <- ScanProgress{
					Phase:          PhaseFullHash,
					FilesScanned:   int(processed.Load()) + preComputedCount,
					CandidateFiles: len(candidates),
				}:
				default:
				}
			}
		}
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case item, ok := <-work:
					if !ok {
						return
					}
					fullHash, err := hashers.FullHash(ctx, item.file.Path)
					if err != nil {
						errCollector.add(wrapHashError(item.file.Path, err))
					} else {
						results <- result{file: item.file, fullHash: fullHash}
					}
					processed.Add(1)
					sendProgress()
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	hashResults := make(map[[32]byte][]FileInfo)
	for r := range results {
		f := r.file
		f.FullHash = r.fullHash
		hashResults[r.fullHash] = append(hashResults[r.fullHash], f)
	}

	for h, files := range preComputed {
		hashResults[h] = append(hashResults[h], files...)
	}

	var groups []DuplicateGroup
	for h, files := range hashResults {
		if len(files) >= 2 {
			groups = append(groups, DuplicateGroup{
				Hash:  h,
				Size:  files[0].Size,
				Files: files,
			})
		}
	}

	return groups, errCollector.result()
}

func SortDuplicateGroups(groups []DuplicateGroup) []DuplicateGroup {
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].ReclaimableBytes() > groups[j].ReclaimableBytes()
	})

	for i := range groups {
		files := groups[i].Files
		sort.SliceStable(files, func(a, b int) bool {
			depthA := pathDepth(files[a].Path)
			depthB := pathDepth(files[b].Path)
			if depthA != depthB {
				return depthA < depthB
			}

			if !files[a].ModTime.Equal(files[b].ModTime) {
				return files[a].ModTime.Before(files[b].ModTime)
			}

			lenA := len(files[a].Path)
			lenB := len(files[b].Path)
			if lenA != lenB {
				return lenA < lenB
			}

			return files[a].Path < files[b].Path
		})

		if len(files) > 0 {
			files[0].IsSuggestedKeep = true
		}
		groups[i].Files = files
	}

	return groups
}

func Scan(ctx context.Context, cfg *config.Config, roots []string, progress chan<- ScanProgress) (*ScanResult, error) {
	return ScanWithHashers(ctx, cfg, roots, progress, DefaultHashers)
}

func ScanWithHashers(ctx context.Context, cfg *config.Config, roots []string, progress chan<- ScanProgress, hashers Hashers) (*ScanResult, error) {
	startTime := time.Now()

	walker := NewWalker(roots, cfg)
	walkResult := walker.WalkWithErrors(ctx, progress)

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	files := walkResult.Files
	allErrors := walkResult.Errors

	var totalSize int64
	for _, f := range files {
		totalSize += f.Size
	}

	sendPhaseProgress := func(phase ScanPhase, scanned, candidates, groups int) {
		if progress == nil {
			return
		}
		select {
		case progress <- ScanProgress{
			Phase:          phase,
			FilesScanned:   scanned,
			CandidateFiles: candidates,
			Groups:         groups,
		}:
		default:
		}
	}

	sendPhaseProgress(PhaseGroupingSize, len(files), 0, 0)

	sizeGroups := GroupBySize(files)

	var candidateFiles []FileInfo
	for _, group := range sizeGroups {
		candidateFiles = append(candidateFiles, group...)
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	sendPhaseProgress(PhasePartialHash, 0, len(candidateFiles), len(sizeGroups))

	workers := cfg.EffectiveParallel()

	var partialHashCandidates []FileInfo
	for _, group := range sizeGroups {
		partialGroups, errs := GroupByPartialHashWithHashers(ctx, group, workers, progress, hashers)
		allErrors = appendErrorsWithLimit(allErrors, errs)

		for _, pgroup := range partialGroups {
			partialHashCandidates = append(partialHashCandidates, pgroup...)
		}
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	sendPhaseProgress(PhaseFullHash, 0, len(partialHashCandidates), 0)

	duplicateGroups, errs := GroupByFullHashWithHashers(ctx, partialHashCandidates, workers, progress, hashers)
	allErrors = appendErrorsWithLimit(allErrors, errs)

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	sortedGroups := SortDuplicateGroups(duplicateGroups)

	var reclaimable int64
	for _, g := range sortedGroups {
		reclaimable += g.ReclaimableBytes()
	}

	sendPhaseProgress(PhaseComplete, len(files), len(partialHashCandidates), len(sortedGroups))

	return &ScanResult{
		Groups:      sortedGroups,
		TotalFiles:  len(files),
		TotalSize:   totalSize,
		Reclaimable: reclaimable,
		Errors:      allErrors,
		Duration:    time.Since(startTime),
	}, nil
}

func appendErrorsWithLimit(existing, new []ScanError) []ScanError {
	if len(existing) >= maxErrors {
		return existing
	}
	remaining := maxErrors - len(existing)
	if len(new) <= remaining {
		return append(existing, new...)
	}
	return append(existing, new[:remaining]...)
}

func pathDepth(path string) int {
	cleaned := filepath.Clean(path)
	return strings.Count(cleaned, string(filepath.Separator))
}

func effectiveWorkers() int {
	numCPU := runtime.NumCPU()
	if numCPU > 4 {
		return 4
	}
	return numCPU
}

func wrapHashError(path string, err error) ScanError {
	var scanErr ScanError
	if errors.As(err, &scanErr) {
		return scanErr
	}
	return ScanError{
		Path:     path,
		Category: categorizeError(err),
		Err:      err,
		Time:     time.Now(),
	}
}
