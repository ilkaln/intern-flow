package database

import (
	"context"
	"encoding/json"
	"intern-flow/internal/models"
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

	getTracksByCourseIDQuery string = `
		SELECT t.track_id, t.creator_id, t.name, t.description, t.attachments, t.creation_time
		FROM course_tracks ct
		INNER JOIN tracks t ON ct.track_id = t.track_id
		WHERE ct.course_id = $1;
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
	attachmentsJSON := []byte("[]")

	if track.Attachments != nil {
		attachmentsJSON, err = json.Marshal(track.Attachments)
		if err != nil {
			return models.ErrFailedMarshalAttachments.Wrap(err)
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
		return models.ErrDatabaseRequest.Wrap(err)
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
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}

	if len(attachmentsBytes) > 0 {
		if err = json.Unmarshal(attachmentsBytes, &track.Attachments); err != nil {
			return nil, models.ErrFailedUnmarshalAttachments.Wrap(err)
		}
	} else {
		track.Attachments = make([]models.Attachment, 0)
	}

	return &track, nil
}

func (s *Storage) GetTracksByCourseID(ctx context.Context, courseID int64) ([]models.Track, error) {

	rows, err := s.db.QueryContext(ctx, getTracksByCourseIDQuery, courseID)
	if err != nil {
		return nil, models.ErrDatabaseRequest.Wrap(err)
	}
	defer rows.Close()

	tracks := make([]models.Track, 0)

	for rows.Next() {
		var (
			track            models.Track
			attachmentsBytes []byte
		)

		err := rows.Scan(
			&track.TrackID,
			&track.CreatorID,
			&track.Name,
			&track.Description,
			&attachmentsBytes,
			&track.CreationTime,
		)
		if err != nil {
			return nil, models.ErrScanObject.Wrap(err)
		}

		if len(attachmentsBytes) > 0 {
			if err = json.Unmarshal(attachmentsBytes, &track.Attachments); err != nil {
				return nil, models.ErrFailedUnmarshalAttachments.Wrap(err)
			}
		} else {
			track.Attachments = make([]models.Attachment, 0)
		}

		tracks = append(tracks, track)
	}

	if err = rows.Err(); err != nil {
		return nil, models.ErrRowsIteration.Wrap(err)
	}

	return tracks, nil
}

func (s *Storage) UpdateTrack(ctx context.Context, track *models.Track) error {
	var err error

	attachmentsJSON := []byte("[]")

	if track.Attachments != nil {
		attachmentsJSON, err = json.Marshal(track.Attachments)
		if err != nil {
			return models.ErrFailedMarshalAttachments.Wrap(err)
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
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}

func (s *Storage) DeleteTrack(ctx context.Context, trackID int64) error {
	_, err := s.db.ExecContext(ctx, deleteTrackQuery, trackID)
	if err != nil {
		return models.ErrDatabaseRequest.Wrap(err)
	}

	return nil
}
