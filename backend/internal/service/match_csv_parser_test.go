package service

import (
	"strings"
	"testing"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
)

const validMatchCSV = `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,Arsenal,Chelsea,2,1,6,4
2026-08-16,Liverpool,Manchester City,1,1,8,5
`

func TestParseMatchesCSVSuccess(t *testing.T) {
	matches, err := ParseMatchesCSV(strings.NewReader(validMatchCSV))
	if err != nil {
		t.Fatalf("failed to parse CSV: %v", err)
	}

	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d", len(matches))
	}

	first := matches[0]

	if first.HomeTeam != "Arsenal" {
		t.Errorf("expected Arsenal, got %s", first.HomeTeam)
	}

	if first.AwayTeam != "Chelsea" {
		t.Errorf("expected Chelsea, got %s", first.AwayTeam)
	}

	if first.FTHG != 2 || first.FTAG != 1 {
		t.Errorf(
			"unexpected score: %d-%d",
			first.FTHG,
			first.FTAG,
		)
	}

	if first.HST == nil || *first.HST != 6 {
		t.Error("expected HST to be 6")
	}

	if first.AST == nil || *first.AST != 4 {
		t.Error("expected AST to be 4")
	}
}

func TestParseMatchesCSVSupportsNullableShots(t *testing.T) {
	csvData := `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,Arsenal,Chelsea,2,1,,NA
2026-08-16,Liverpool,Manchester City,1,1,NaN,null
`

	matches, err := ParseMatchesCSV(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("failed to parse nullable values: %v", err)
	}

	for i, match := range matches {
		if match.HST != nil {
			t.Errorf("match %d: expected nil HST", i)
		}

		if match.AST != nil {
			t.Errorf("match %d: expected nil AST", i)
		}
	}
}

func TestParseMatchesCSVSupportsBOM(t *testing.T) {
	csvData := "\uFEFF" + validMatchCSV

	matches, err := ParseMatchesCSV(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("failed to parse CSV with BOM: %v", err)
	}

	if len(matches) != 2 {
		t.Errorf("expected 2 matches, got %d", len(matches))
	}
}

func TestParseMatchesCSVReturnsEmptyWhenNoRecords(t *testing.T) {
	csvData := `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST`

	matches, err := ParseMatchesCSV(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(matches))
	}
}

func TestParseMatchesCSVRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "empty CSV",
			input:   "",
			wantErr: "CSV file is empty",
		},
		{
			name: "missing column",
			input: `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST
2026-08-15,Arsenal,Chelsea,2,1,6`,
			wantErr: `required CSV column "AST" not found`,
		},
		{
			name: "duplicate column",
			input: `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST,Date
2026-08-15,Arsenal,Chelsea,2,1,6,4,2026-08-15`,
			wantErr: `duplicate CSV column "Date"`,
		},
		{
			name: "invalid date",
			input: `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
invalid-date,Arsenal,Chelsea,2,1,6,4`,
			wantErr: "invalid date",
		},
		{
			name: "empty team",
			input: `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,,Chelsea,2,1,6,4`,
			wantErr: "home team or away team is empty",
		},
		{
			name: "same teams",
			input: `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,Arsenal,arsenal,2,1,6,4`,
			wantErr: "home team and away team must be different",
		},
		{
			name: "invalid home goals",
			input: `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,Arsenal,Chelsea,abc,1,6,4`,
			wantErr: "invalid FTHG",
		},
		{
			name: "negative away goals",
			input: `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,Arsenal,Chelsea,2,-1,6,4`,
			wantErr: "invalid FTAG",
		},
		{
			name: "negative home shots",
			input: `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,Arsenal,Chelsea,2,1,-1,4`,
			wantErr: "invalid HST",
		},
		{
			name: "invalid away shots",
			input: `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,Arsenal,Chelsea,2,1,6,abc`,
			wantErr: "invalid AST",
		},
		{
			name: "inconsistent field count",
			input: `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,Arsenal,Chelsea,2,1,6`,
			wantErr: "CSV line 2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseMatchesCSV(strings.NewReader(tt.input))

			if err == nil {
				t.Fatal("expected parsing error")
			}

			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf(
					"expected error containing %q, got %q",
					tt.wantErr,
					err.Error(),
				)
			}
		})
	}
}

// Ensure the parser output uses the expected Match model.
func TestParseMatchesCSVReturnsMatchModels(t *testing.T) {
	matches, err := ParseMatchesCSV(strings.NewReader(validMatchCSV))
	if err != nil {
		t.Fatalf("failed to parse CSV: %v", err)
	}

	var _ models.Match = matches[0]
}
