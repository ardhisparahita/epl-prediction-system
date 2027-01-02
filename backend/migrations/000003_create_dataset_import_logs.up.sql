CREATE TABLE dataset_import_logs (
    id BIGSERIAL PRIMARY KEY,
    admin_id BIGINT NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_size_bytes BIGINT NOT NULL CHECK (file_size_bytes >= 0),
    status VARCHAR(20) NOT NULL DEFAULT 'processing' CHECK (
        status IN (
            'processing',
            'success',
            'failed'
        )
    ),
    total_records BIGINT NOT NULL DEFAULT 0 CHECK (total_records >= 0),
    inserted_records BIGINT NOT NULL DEFAULT 0 CHECK (inserted_records >= 0),
    skipped_duplicates BIGINT NOT NULL DEFAULT 0 CHECK (skipped_duplicates >= 0),
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMPTZ,
    CONSTRAINT fk_dataset_import_logs_admin FOREIGN KEY (admin_id) REFERENCES users (id) ON DELETE RESTRICT
);

CREATE INDEX idx_dataset_import_logs_created_at ON dataset_import_logs (created_at DESC);

CREATE INDEX idx_dataset_import_logs_admin_created_at ON dataset_import_logs (admin_id, created_at DESC);

CREATE INDEX idx_dataset_import_logs_status_created_at ON dataset_import_logs (status, created_at DESC);