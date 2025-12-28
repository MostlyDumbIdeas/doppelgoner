package scan

import (
	"github.com/MostlyDumbIdeas/doppelgoner/internal/errors"
)

func CategorizeError(err error) errors.Category {
	return errors.CategorizeError(err)
}

func WrapError(path string, err error) ScanError {
	return errors.WrapError(path, err)
}

func NewExecutionError(path string, action FileAction, err error) ExecutionError {
	return ExecutionError{
		Path:     path,
		Action:   action,
		Category: errors.CategorizeError(err),
		Err:      err,
		Time:     errors.WrapError(path, err).Time,
	}
}

type ErrorSummary struct {
	Total       int
	ByCategory  map[errors.Category]int
	SamplePaths map[errors.Category]string
}

func SummarizeErrors(errs []ScanError) ErrorSummary {
	summary := ErrorSummary{
		Total:       len(errs),
		ByCategory:  make(map[errors.Category]int),
		SamplePaths: make(map[errors.Category]string),
	}

	for _, e := range errs {
		summary.ByCategory[e.Category]++
		if _, exists := summary.SamplePaths[e.Category]; !exists {
			summary.SamplePaths[e.Category] = e.Path
		}
	}

	return summary
}

func (s ErrorSummary) HasErrors() bool {
	return s.Total > 0
}

func (s ErrorSummary) CountByCategory(cat errors.Category) int {
	return s.ByCategory[cat]
}
