package dto

// DatasetStatistics represents a summary of stored historical matches.
type DatasetStatistics struct {
	TotalMatches   int64   `json:"total_matches"`
	TotalTeams     int64   `json:"total_teams"`
	FirstMatchDate *string `json:"first_match_date"`
	LastMatchDate  *string `json:"last_match_date"`
}
