package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MatchRepository handles historical match queries.
type MatchRepository struct {
	db *gorm.DB
}

type MatchFilters struct {
	Team string
	From *time.Time
	To   *time.Time
}

// DatasetStatistics contains summary information about stored matches.
type DatasetStatistics struct {
	TotalMatches   int64      `gorm:"column:total_matches"`
	TotalTeams     int64      `gorm:"column:total_teams"`
	FirstMatchDate *time.Time `gorm:"column:first_match_date"`
	LastMatchDate  *time.Time `gorm:"column:last_match_date"`
}

const matchImportBatchSize = 500

// NewMatchRepository creates a new match repository.
func NewMatchRepository(db *gorm.DB) (*MatchRepository, error) {
	if db == nil {
		return nil, errors.New("database connection is required")
	}

	return &MatchRepository{
		db: db,
	}, nil
}

// FindRecentByTeam retrieves the most recent matches involving a team
// before the specified fixture date.
func (r *MatchRepository) FindRecentByTeam(
	ctx context.Context,
	team string,
	before time.Time,
	limit int,
) ([]models.Match, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("match repository is not initialized")
	}

	team = strings.TrimSpace(team)
	if team == "" {
		return nil, errors.New("team name is required")
	}

	if limit <= 0 {
		return nil, errors.New("limit must be greater than zero")
	}

	var matches []models.Match

	err := r.db.WithContext(ctx).
		Where(
			"(home_team = ? OR away_team = ?) AND date < ?",
			team,
			team,
			before.Format(time.DateOnly),
		).
		Order("date DESC").
		Order("id DESC").
		Limit(limit).
		Find(&matches).
		Error

	if err != nil {
		return nil, fmt.Errorf(
			"find recent matches for team %q: %w",
			team,
			err,
		)
	}

	return matches, nil
}

// FindMatches retrieves completed matches with filters and pagination.
func (r *MatchRepository) FindMatches(
	ctx context.Context,
	filters MatchFilters,
	limit int,
	offset int,
) ([]models.Match, int64, error) {
	if r == nil || r.db == nil {
		return nil, 0, errors.New("match repository is not initialized")
	}

	if limit <= 0 {
		return nil, 0, errors.New("limit must be greater than zero")
	}

	if offset < 0 {
		return nil, 0, errors.New("offset must not be negative")
	}

	filters.Team = strings.TrimSpace(filters.Team)

	if filters.From != nil && filters.To != nil &&
		filters.From.After(*filters.To) {
		return nil, 0, errors.New("start date must not be after end date")
	}

	applyFilters := func(query *gorm.DB) *gorm.DB {
		if filters.Team != "" {
			query = query.Where(
				"(LOWER(home_team) = LOWER(?) OR LOWER(away_team) = LOWER(?))",
				filters.Team,
				filters.Team,
			)
		}

		if filters.From != nil {
			query = query.Where(
				"date >= ?",
				filters.From.Format(time.DateOnly),
			)
		}

		if filters.To != nil {
			query = query.Where(
				"date <= ?",
				filters.To.Format(time.DateOnly),
			)
		}

		return query
	}

	var total int64

	countQuery := applyFilters(
		r.db.WithContext(ctx).Model(&models.Match{}),
	)

	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count matches: %w", err)
	}

	var matches []models.Match

	listQuery := applyFilters(
		r.db.WithContext(ctx).Model(&models.Match{}),
	)

	err := listQuery.
		Order("date DESC").
		Order("id DESC").
		Limit(limit).
		Offset(offset).
		Find(&matches).
		Error

	if err != nil {
		return nil, 0, fmt.Errorf("find matches: %w", err)
	}

	return matches, total, nil
}

// ImportMatches inserts historical matches in batches.
// Existing fixtures are skipped based on the unique fixture constraint.
func (r *MatchRepository) ImportMatches(
	ctx context.Context,
	matches []models.Match,
) (int64, error) {
	if r == nil || r.db == nil {
		return 0, errors.New("match repository is not initialized")
	}

	if len(matches) == 0 {
		return 0, nil
	}

	result := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "date"},
				{Name: "home_team"},
				{Name: "away_team"},
			},
			DoNothing: true,
		}).
		CreateInBatches(&matches, matchImportBatchSize)

	if result.Error != nil {
		return 0, fmt.Errorf(
			"import historical matches: %w",
			result.Error,
		)
	}

	return result.RowsAffected, nil
}

// GetDatasetStatistics retrieves summary statistics for historical matches.
func (r *MatchRepository) GetDatasetStatistics(
	ctx context.Context,
) (DatasetStatistics, error) {
	var statistics DatasetStatistics

	if r == nil || r.db == nil {
		return statistics, errors.New("match repository is not initialized")
	}

	const query = `
        SELECT
            COUNT(*) AS total_matches,
            (
                SELECT COUNT(*)
                FROM (
                    SELECT LOWER(BTRIM(home_team)) AS team
                    FROM matches

                    UNION

                    SELECT LOWER(BTRIM(away_team)) AS team
                    FROM matches
                ) AS unique_teams
            ) AS total_teams,
            MIN(date) AS first_match_date,
            MAX(date) AS last_match_date
        FROM matches
    `

	if err := r.db.WithContext(ctx).
		Raw(query).
		Scan(&statistics).
		Error; err != nil {
		return statistics, fmt.Errorf(
			"retrieve dataset statistics: %w",
			err,
		)
	}

	return statistics, nil
}

// DatasetQualityReport contains data quality findings for stored matches.
type DatasetQualityReport struct {
	TotalMatches               int64 `gorm:"column:total_matches"`
	MissingHSTRecords          int64 `gorm:"column:missing_hst_records"`
	MissingASTRecords          int64 `gorm:"column:missing_ast_records"`
	IncompleteShotRecords      int64 `gorm:"column:incomplete_shot_records"`
	EmptyHomeTeamNames         int64 `gorm:"column:empty_home_team_names"`
	EmptyAwayTeamNames         int64 `gorm:"column:empty_away_team_names"`
	SameTeamFixtures           int64 `gorm:"column:same_team_fixtures"`
	TeamNameVariantGroups      int64 `gorm:"column:team_name_variant_groups"`
	TeamNameVariantNames       int64 `gorm:"column:team_name_variant_names"`
	NormalizedDuplicateGroups  int64 `gorm:"column:normalized_duplicate_groups"`
	NormalizedDuplicateRecords int64 `gorm:"column:normalized_duplicate_records"`
}

// GetDatasetQualityReport analyzes data quality in historical matches.
func (r *MatchRepository) GetDatasetQualityReport(
	ctx context.Context,
) (DatasetQualityReport, error) {
	var report DatasetQualityReport

	if r == nil || r.db == nil {
		return report, errors.New("match repository is not initialized")
	}

	const query = `
        WITH team_names AS (
            SELECT home_team AS team_name
            FROM matches

            UNION ALL

            SELECT away_team AS team_name
            FROM matches
        ),
        team_name_variants AS (
            SELECT
                LOWER(BTRIM(team_name)) AS normalized_name,
                COUNT(DISTINCT team_name) AS variant_count
            FROM team_names
            WHERE BTRIM(team_name) <> ''
            GROUP BY LOWER(BTRIM(team_name))
            HAVING COUNT(DISTINCT team_name) > 1
        ),
        normalized_duplicate_fixtures AS (
            SELECT
                date,
                LOWER(BTRIM(home_team)) AS home_team,
                LOWER(BTRIM(away_team)) AS away_team,
                COUNT(*) AS record_count
            FROM matches
            WHERE
                BTRIM(home_team) <> ''
                AND BTRIM(away_team) <> ''
            GROUP BY
                date,
                LOWER(BTRIM(home_team)),
                LOWER(BTRIM(away_team))
            HAVING COUNT(*) > 1
        )
        SELECT
            COUNT(*) AS total_matches,

            COUNT(*) FILTER (
                WHERE hst IS NULL
            ) AS missing_hst_records,

            COUNT(*) FILTER (
                WHERE ast IS NULL
            ) AS missing_ast_records,

            COUNT(*) FILTER (
                WHERE hst IS NULL OR ast IS NULL
            ) AS incomplete_shot_records,

            COUNT(*) FILTER (
                WHERE BTRIM(home_team) = ''
            ) AS empty_home_team_names,

            COUNT(*) FILTER (
                WHERE BTRIM(away_team) = ''
            ) AS empty_away_team_names,

            COUNT(*) FILTER (
                WHERE
                    BTRIM(home_team) <> ''
                    AND BTRIM(away_team) <> ''
                    AND LOWER(BTRIM(home_team)) = LOWER(BTRIM(away_team))
            ) AS same_team_fixtures,

            COALESCE(
                (SELECT COUNT(*) FROM team_name_variants),
                0
            ) AS team_name_variant_groups,

            COALESCE(
                (SELECT SUM(variant_count) FROM team_name_variants),
                0
            ) AS team_name_variant_names,

            COALESCE(
                (SELECT COUNT(*) FROM normalized_duplicate_fixtures),
                0
            ) AS normalized_duplicate_groups,

            COALESCE(
                (SELECT SUM(record_count)
                 FROM normalized_duplicate_fixtures),
                0
            ) AS normalized_duplicate_records

        FROM matches
    `

	if err := r.db.WithContext(ctx).
		Raw(query).
		Scan(&report).
		Error; err != nil {
		return report, fmt.Errorf(
			"retrieve dataset quality report: %w",
			err,
		)
	}

	return report, nil
}
