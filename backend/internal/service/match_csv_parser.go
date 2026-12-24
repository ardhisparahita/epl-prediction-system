package service

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
)

// ParseMatchesCSV parses and validates historical match CSV data.
func ParseMatchesCSV(input io.Reader) ([]models.Match, error) {
	if input == nil {
		return nil, fmt.Errorf("CSV input is required")
	}

	reader := csv.NewReader(input)
	reader.TrimLeadingSpace = true

	// Read CSV header.
	header, err := reader.Read()
	if err != nil {
		if err == io.EOF {
			return nil, fmt.Errorf("CSV file is empty")
		}

		return nil, fmt.Errorf("read CSV header: %w", err)
	}

	// Normalize column names and create column indexes.
	columns := make(map[string]int, len(header))

	for i, name := range header {
		name = strings.TrimSpace(name)
		name = strings.TrimPrefix(name, "\uFEFF")

		if name == "" {
			return nil, fmt.Errorf("CSV header contains an empty column name")
		}

		if _, exists := columns[name]; exists {
			return nil, fmt.Errorf("duplicate CSV column %q", name)
		}

		columns[name] = i
	}

	// Required CSV columns.
	required := []string{
		"Date",
		"HomeTeam",
		"AwayTeam",
		"FTHG",
		"FTAG",
		"HST",
		"AST",
	}

	for _, name := range required {
		if _, exists := columns[name]; !exists {
			return nil, fmt.Errorf(
				"required CSV column %q not found",
				name,
			)
		}
	}

	// Require every record to have the same number of fields as the header.
	reader.FieldsPerRecord = len(header)

	var matches []models.Match

	for line := 2; ; line++ {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("CSV line %d: %w", line, err)
		}

		get := func(column string) string {
			return strings.TrimSpace(record[columns[column]])
		}

		// Validate match date.
		matchDate, err := time.Parse(
			time.DateOnly,
			get("Date"),
		)
		if err != nil {
			return nil, fmt.Errorf(
				"CSV line %d: invalid date: %w",
				line,
				err,
			)
		}

		// Validate team names.
		homeTeam := get("HomeTeam")
		awayTeam := get("AwayTeam")

		if homeTeam == "" || awayTeam == "" {
			return nil, fmt.Errorf(
				"CSV line %d: home team or away team is empty",
				line,
			)
		}

		if strings.EqualFold(homeTeam, awayTeam) {
			return nil, fmt.Errorf(
				"CSV line %d: home team and away team must be different",
				line,
			)
		}

		// Validate full-time goals.
		fthg, err := strconv.Atoi(get("FTHG"))
		if err != nil || fthg < 0 {
			return nil, fmt.Errorf(
				"CSV line %d: invalid FTHG",
				line,
			)
		}

		ftag, err := strconv.Atoi(get("FTAG"))
		if err != nil || ftag < 0 {
			return nil, fmt.Errorf(
				"CSV line %d: invalid FTAG",
				line,
			)
		}

		// Validate nullable shots on target.
		hst, err := parseCSVNullableInt(get("HST"))
		if err != nil {
			return nil, fmt.Errorf(
				"CSV line %d: invalid HST: %w",
				line,
				err,
			)
		}

		ast, err := parseCSVNullableInt(get("AST"))
		if err != nil {
			return nil, fmt.Errorf(
				"CSV line %d: invalid AST: %w",
				line,
				err,
			)
		}

		matches = append(matches, models.Match{
			Date:     matchDate,
			HomeTeam: homeTeam,
			AwayTeam: awayTeam,
			FTHG:     fthg,
			FTAG:     ftag,
			HST:      hst,
			AST:      ast,
		})
	}

	return matches, nil
}

// parseCSVNullableInt parses an optional non-negative integer.
func parseCSVNullableInt(value string) (*int, error) {
	if value == "" ||
		strings.EqualFold(value, "NA") ||
		strings.EqualFold(value, "NaN") ||
		strings.EqualFold(value, "null") {
		return nil, nil
	}

	number, err := strconv.Atoi(value)
	if err != nil {
		return nil, err
	}

	if number < 0 {
		return nil, fmt.Errorf("value cannot be negative")
	}

	return &number, nil
}
