package dto

// DatasetQualityReport represents data quality findings.
type DatasetQualityReport struct {
	TotalMatches               int64 `json:"total_matches"`
	MissingHSTRecords          int64 `json:"missing_hst_records"`
	MissingASTRecords          int64 `json:"missing_ast_records"`
	IncompleteShotRecords      int64 `json:"incomplete_shot_records"`
	EmptyHomeTeamNames         int64 `json:"empty_home_team_names"`
	EmptyAwayTeamNames         int64 `json:"empty_away_team_names"`
	SameTeamFixtures           int64 `json:"same_team_fixtures"`
	TeamNameVariantGroups      int64 `json:"team_name_variant_groups"`
	TeamNameVariantNames       int64 `json:"team_name_variant_names"`
	NormalizedDuplicateGroups  int64 `json:"normalized_duplicate_groups"`
	NormalizedDuplicateRecords int64 `json:"normalized_duplicate_records"`
}
