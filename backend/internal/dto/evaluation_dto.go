package dto

// EvaluationMetadata contains information about the evaluation experiment.
type EvaluationMetadata struct {
	EvaluationSeason          string   `json:"evaluation_season"`
	TrainRows                 int      `json:"train_rows"`
	ValidationRows            int      `json:"validation_rows"`
	TestRows                  int      `json:"test_rows"`
	LiveCompletedRowsExcluded int      `json:"live_completed_rows_excluded"`
	FeatureCount              int      `json:"feature_count"`
	FeatureColumns            []string `json:"feature_columns"`
	ProductionModelVersion    string   `json:"production_model_version"`
	ClassLabels               []string `json:"class_labels"`
}

// EvaluationMetric contains evaluation metrics for one model.
type EvaluationMetric struct {
	Model          string  `json:"model"`
	Accuracy       float64 `json:"accuracy"`
	MacroPrecision float64 `json:"macro_precision"`
	MacroRecall    float64 `json:"macro_recall"`
	MacroF1        float64 `json:"macro_f1"`
	LogLoss        float64 `json:"log_loss"`
}

// ConfusionMatrix contains actual and predicted class results.
type ConfusionMatrix struct {
	Labels []string `json:"labels"`
	Matrix [][]int  `json:"matrix"`
}

// EvaluationConfusionMatrices contains confusion matrices for both models.
type EvaluationConfusionMatrices struct {
	LogisticRegression ConfusionMatrix `json:"logistic_regression"`
	RandomForest       ConfusionMatrix `json:"random_forest"`
}

// LogisticRegressionCoefficient contains coefficients for each class.
type LogisticRegressionCoefficient struct {
	Feature string  `json:"feature"`
	ClassA  float64 `json:"class_a"`
	ClassD  float64 `json:"class_d"`
	ClassH  float64 `json:"class_h"`
}

// EvaluationResponse represents the complete evaluation report.
type EvaluationResponse struct {
	Metadata                       EvaluationMetadata              `json:"metadata"`
	Metrics                        []EvaluationMetric              `json:"metrics"`
	ConfusionMatrices              EvaluationConfusionMatrices     `json:"confusion_matrices"`
	LogisticRegressionCoefficients []LogisticRegressionCoefficient `json:"logistic_regression_coefficients"`
}
