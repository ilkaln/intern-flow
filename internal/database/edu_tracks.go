package database

import (
	"context"
	"encoding/json"
	"fmt"
	"intern-flow/internal/crypto"
	"intern-flow/internal/models"
	"time"
)

const (
	addTrackQuery string = `
		INSERT INTO tracks (track_id, creator_id, name, description, attachments, creation_time)
		VALUES ($1, $2, $3, $4, $5, $6);
	`

	getTrackByIDQuery string = `
		SELECT track_id, creator_id,  name, description, attachments, creation_time
		FROM tracks
		WHERE track_id = $1;
	`

	updateTrackQuery string = `
		UPDATE tracks
		SET name = $2, description = $3, attachments = $4
		WHERE track_id = $1;
	`

	deleteTrackQuery string = `
		DELETE FROM tracks
		WHERE track_id = $1;
	`
)

func (s *Storage) AddTrack(ctx context.Context, track *models.Track) error {
	var err error

	track.TrackID, err = crypto.GenerateUniqueID()
	if err != nil {
		return fmt.Errorf("Failed generation ID: %w", err)
	}

	track.CreationTime = time.Now()

	attachmentsJSON := []byte("[]")

	if track.Attachments != nil {
		attachmentsJSON, err = json.Marshal(track.Attachments)
		if err != nil {
			return fmt.Errorf("Failed marshal of attachments: %w", err)
		}
	}

	_, err = s.db.ExecContext(ctx, addTrackQuery,
		track.TrackID,
		track.CreatorID,
		track.Name,
		track.Description,
		attachmentsJSON,
		track.CreationTime,
	)

	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}

	return nil
}

func (s *Storage) GetTrackByID(ctx context.Context, trackID int64) (*models.Track, error) {
	var (
		track            models.Track
		attachmentsBytes []byte
	)

	err := s.db.QueryRowContext(ctx, getTrackByIDQuery, trackID).Scan(
		&track.TrackID,
		&track.CreatorID,
		&track.Name,
		&track.Description,
		&attachmentsBytes,
		&track.CreationTime,
	)
	if err != nil {
		return nil, fmt.Errorf("Failed request to database: %w", err)
	}

	if len(attachmentsBytes) > 0 {
		if err = json.Unmarshal(attachmentsBytes, &track.Attachments); err != nil {
			return nil, fmt.Errorf("Failed unmarshaling of attachments: %w", err)
		}
	} else {
		track.Attachments = make([]models.Attachment, 0)
	}

	return &track, nil
}

func (s *Storage) UpdateTrack(ctx context.Context, track *models.Track) error {
	var err error

	attachmentsJSON := []byte("[]")

	if track.Attachments != nil {
		attachmentsJSON, err = json.Marshal(track.Attachments)
		if err != nil {
			return fmt.Errorf("Failed marshaling of attachments: %w", err)
		}
	}

	_, err = s.db.ExecContext(
		ctx,
		updateTrackQuery,
		track.TrackID,
		track.Name,
		track.Description,
		attachmentsJSON,
	)

	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}

	return nil
}

func (s *Storage) DeleteTrack(ctx context.Context, trackID int64) error {
	_, err := s.db.ExecContext(ctx, deleteTrackQuery, trackID)
	if err != nil {
		return fmt.Errorf("Failed request to database: %w", err)
	}

	return nil
}
