package tvchannels

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rodriez/RodriTV/internal/sqlc"
)

// TvChannelsStoreRepository implements TvChannelStoreGateway
// persisting TV channels in the database via sqlc.
type TvChannelsStoreRepository struct {
	db *sqlc.Queries
}

// NewRepository creates a new TvChannelsStoreRepository instance.
// It receives db, the sqlc-generated queries used to access the database.
// It returns the initialized repository.
func NewRepository(db *sqlc.Queries) TvChannelsStoreRepository {
	return TvChannelsStoreRepository{
		db: db,
	}
}

// Create inserts a new TV channel into the database.
// It receives the context and the candidate channel to persist.
// It returns nil on success; it returns ErrInternal if signal
// serialization fails or ErrDBInternal if the insert fails.
func (repo *TvChannelsStoreRepository) Create(ctx context.Context, candidate *TvChannel) error {
	signalsJson, err := json.Marshal(candidate.Signals)
	if err != nil {
		slog.Error("error marshalling signals to json", "error", err.Error())
		return ErrInternal
	}

	args := sqlc.CreateChannelParams{
		ID:           candidate.ID,
		Name:         candidate.Name,
		Logo:         candidate.Logo,
		ListPosition: int32(candidate.ListPosition),
		Status:       string(candidate.Status),
		Signals:      signalsJson,
		CreatedAt: pgtype.Timestamptz{
			Time:  candidate.CreatedAt,
			Valid: true,
		},
		UpdatedAt: pgtype.Timestamptz{
			Time:  candidate.UpdatedAt,
			Valid: true,
		},
	}

	_, err = repo.db.CreateChannel(ctx, args)
	if err != nil {
		slog.Error("error trying to insert tvchannel", "args", args, "error", err.Error())
		return ErrDBInternal
	}

	return err
}

// GetByID looks up a TV channel in the database by its ID.
// It receives the context and the id of the channel to find.
// It returns the found channel, an empty channel if it does not exist, or an
// error (ErrDBInternal or ErrInvalidStoredJson) if the operation fails.
func (repo *TvChannelsStoreRepository) GetByID(ctx context.Context, id string) (TvChannel, error) {
	resultSet, err := repo.db.GetChannelByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return TvChannel{}, nil
	} else if err != nil {
		slog.Error("error trying to insert tvchannel", "id", id, "error", err.Error())
		return TvChannel{}, ErrDBInternal
	}

	channel, err := Record(resultSet).ToTvChannel()
	if err != nil {
		return TvChannel{}, err
	}

	return channel, nil
}

// Replace updates the data of an existing TV channel in the database.
// It receives the context and the candidate channel with the new data.
// It returns nil on success; it returns ErrInternal if signal
// serialization fails or ErrDBInternal if the update fails.
func (repo *TvChannelsStoreRepository) Replace(ctx context.Context, candidate *TvChannel) error {
	signalsJson, err := json.Marshal(candidate.Signals)
	if err != nil {
		slog.Error("error marshalling signals to json", "error", err.Error())
		return ErrInternal
	}

	args := sqlc.ReplaceChannelParams{
		ID:           candidate.ID,
		Name:         candidate.Name,
		Logo:         candidate.Logo,
		ListPosition: int32(candidate.ListPosition),
		Status:       string(candidate.Status),
		Signals:      signalsJson,
		UpdatedAt: pgtype.Timestamptz{
			Time:  candidate.UpdatedAt,
			Valid: true,
		},
	}

	_, err = repo.db.ReplaceChannel(ctx, args)
	if err != nil {
		slog.Error("error trying to insert tvchannel", "id", candidate.ID, "args", args, "error", err.Error())
		return ErrDBInternal
	}

	return err
}

// Delete removes a TV channel from the database by its ID.
// It receives the context and the id of the channel to delete.
// It returns nil on success or ErrDBInternal if the operation fails.
func (repo *TvChannelsStoreRepository) Delete(ctx context.Context, id string) error {
	err := repo.db.DeleteChannel(ctx, id)
	if err != nil {
		slog.Error("error trying to delete tvchannel", "id", id, "error", err.Error())
		return ErrDBInternal
	}

	return nil
}

// List fetches all TV channels stored in the database,
// skipping records whose stored data is invalid.
// It returns the list of channels (empty if there are no records) or
// ErrInternal if the query fails.
func (repo *TvChannelsStoreRepository) List(ctx context.Context) ([]TvChannel, error) {
	resultSet, err := repo.db.ListChannels(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		slog.Error("error trying to get tvchannels list", "error", err.Error())
		return nil, ErrInternal
	}

	list := []TvChannel{}

	for _, rs := range resultSet {
		channel, err := Record(rs).ToTvChannel()
		if err != nil {
			slog.Warn("ingoring tv channel from list", "id", rs.ID, "error", err.Error())
			continue
		}

		list = append(list, channel)
	}

	return list, nil
}
