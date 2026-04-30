package storage

import (
	"database/sql"
	"job-hunter/internal/providers"
	"time"
	"github.com/lib/pq"
)

func SaveJob(db *sql.DB, job providers.Job) (string, error) {
	now := time.Now()

	var existingID int

	query := `
		SELECT id
		FROM jobs
		WHERE external_id = $1
	`

	err := db.QueryRow(query, job.ExternalID).Scan(&existingID)

	// Job does not exist → insert new row
	if err == sql.ErrNoRows {
		insertQuery := `
			INSERT INTO jobs (
				external_id,
				company,
				title,
				location,
				job_url,
				first_seen_at,
				last_seen_at,
				last_updated_at,
				is_active
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		`

		_, err = db.Exec(
			insertQuery,
			job.ExternalID,
			job.Company,
			job.Title,
			job.Location,
			job.URL,
			now,
			now,
			now,
			true,
		)

		return "inserted", err
	}

	// Real DB error
	if err != nil {
		return "", err
	}

	// Job exists → update last_seen_at
	updateQuery := `
		UPDATE jobs
		SET
			last_seen_at = $1,
			is_active = true
		WHERE id = $2
	`

	_, err = db.Exec(
		updateQuery,
		now,
		existingID,
	)

	return "updated", err
}

func MarkMissingJobsInactive(db *sql.DB, company string, activeJobIDs []string) error {
	query := `
		UPDATE jobs
		SET
			is_active = false
		WHERE
			company = $1
			AND external_id NOT IN (
				SELECT UNNEST($2::text[])
			)
	`

	_, err := db.Exec(query, company, pq.Array(activeJobIDs))
	return err
}
