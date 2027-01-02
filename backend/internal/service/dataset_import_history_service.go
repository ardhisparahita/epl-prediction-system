package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/repository"
)

const (
	defaultDatasetImportHistoryLimit = 10
	maxDatasetImportHistoryLimit     = 100
)

// DatasetImportHistoryFinder defines the repository contract.
type DatasetImportHistoryFinder interface {
	FindHistory(
		ctx context.Context,
		filters repository.DatasetImportHistoryFilters,
		limit int,
		offset int,
	) ([]repository.DatasetImportHistoryRecord, int64, error)
}

// DatasetImportHistoryQuery contains history query parameters.
type DatasetImportHistoryQuery struct {
	Status string
	Page   int
	Limit  int
}

// DatasetImportHistoryResult contains history records and pagination metadata.
type DatasetImportHistoryResult struct {
	Items      []repository.DatasetImportHistoryRecord
	Page       int
	Limit      int
	Total      int64
	TotalPages int64
}

// DatasetImportHistoryService handles dataset import history.
type DatasetImportHistoryService struct {
	repository DatasetImportHistoryFinder
}

// NewDatasetImportHistoryService creates a new service.
func NewDatasetImportHistoryService(
	repo DatasetImportHistoryFinder,
) (*DatasetImportHistoryService, error) {
	if repo == nil {
		return nil, errors.New("dataset import history repository is required")
	}

	return &DatasetImportHistoryService{
		repository: repo,
	}, nil
}

// List retrieves dataset import history with pagination.
func (s *DatasetImportHistoryService) List(
	ctx context.Context,
	query DatasetImportHistoryQuery,
) (DatasetImportHistoryResult, error) {
	if s == nil || s.repository == nil {
		return DatasetImportHistoryResult{}, errors.New(
			"dataset import history service is not initialized",
		)
	}

	page := query.Page
	if page == 0 {
		page = 1
	}

	if page < 1 {
		return DatasetImportHistoryResult{}, errors.New(
			"page must be greater than zero",
		)
	}

	limit := query.Limit
	if limit == 0 {
		limit = defaultDatasetImportHistoryLimit
	}

	if limit < 1 || limit > maxDatasetImportHistoryLimit {
		return DatasetImportHistoryResult{}, fmt.Errorf(
			"limit must be between 1 and %d",
			maxDatasetImportHistoryLimit,
		)
	}

	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/limit {
		return DatasetImportHistoryResult{}, errors.New(
			"pagination offset is too large",
		)
	}

	offset := (page - 1) * limit

	filters := repository.DatasetImportHistoryFilters{
		Status: query.Status,
	}

	items, total, err := s.repository.FindHistory(
		ctx,
		filters,
		limit,
		offset,
	)
	if err != nil {
		return DatasetImportHistoryResult{}, fmt.Errorf(
			"list dataset import history: %w",
			err,
		)
	}

	totalPages := (total + int64(limit) - 1) / int64(limit)

	if items == nil {
		items = []repository.DatasetImportHistoryRecord{}
	}

	return DatasetImportHistoryResult{
		Items:      items,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}
