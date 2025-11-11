package database

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *DB {
	return &DB{pool: pool}
}

// Zone represents a game zone
type Zone struct {
	ZoneID      string    `json:"zone_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	MinLevel    int       `json:"min_level"`
	MaxLevel    int       `json:"max_level"`
	Capacity    int       `json:"capacity"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

// Instance represents a zone instance
type Instance struct {
	InstanceID string    `json:"instance_id"`
	ZoneID     string    `json:"zone_id"`
	PlayerCount int      `json:"player_count"`
	MaxPlayers  int      `json:"max_players"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// PlayerPosition represents a player's position in the world
type PlayerPosition struct {
	PlayerID  string    `json:"player_id"`
	ZoneID    string    `json:"zone_id"`
	InstanceID string   `json:"instance_id"`
	X         float64   `json:"x"`
	Y         float64   `json:"y"`
	Z         float64   `json:"z"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Weather represents zone weather
type Weather struct {
	ZoneID      string    `json:"zone_id"`
	WeatherType string    `json:"weather_type"`
	Intensity   float64   `json:"intensity"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Zone operations
func (db *DB) ListZones(ctx context.Context) ([]Zone, error) {
	query := `SELECT zone_id, name, description, min_level, max_level, capacity, is_active, created_at
	          FROM zones WHERE is_active = true ORDER BY name`

	rows, err := db.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var zones []Zone
	for rows.Next() {
		var z Zone
		err := rows.Scan(&z.ZoneID, &z.Name, &z.Description, &z.MinLevel, &z.MaxLevel, &z.Capacity, &z.IsActive, &z.CreatedAt)
		if err != nil {
			return nil, err
		}
		zones = append(zones, z)
	}

	return zones, nil
}

func (db *DB) GetZone(ctx context.Context, zoneID string) (*Zone, error) {
	query := `SELECT zone_id, name, description, min_level, max_level, capacity, is_active, created_at
	          FROM zones WHERE zone_id = $1`

	var z Zone
	err := db.pool.QueryRow(ctx, query, zoneID).Scan(
		&z.ZoneID, &z.Name, &z.Description, &z.MinLevel, &z.MaxLevel, &z.Capacity, &z.IsActive, &z.CreatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &z, nil
}

// Instance operations
func (db *DB) CreateInstance(ctx context.Context, zoneID string, maxPlayers int) (*Instance, error) {
	instanceID := uuid.New().String()
	now := time.Now()
	expiresAt := now.Add(4 * time.Hour)

	query := `INSERT INTO instances (instance_id, zone_id, player_count, max_players, created_at, expires_at)
	          VALUES ($1, $2, $3, $4, $5, $6)
	          RETURNING instance_id, zone_id, player_count, max_players, created_at, expires_at`

	var inst Instance
	err := db.pool.QueryRow(ctx, query, instanceID, zoneID, 0, maxPlayers, now, expiresAt).Scan(
		&inst.InstanceID, &inst.ZoneID, &inst.PlayerCount, &inst.MaxPlayers, &inst.CreatedAt, &inst.ExpiresAt,
	)
	if err != nil {
		return nil, err
	}

	return &inst, nil
}

func (db *DB) GetInstance(ctx context.Context, instanceID string) (*Instance, error) {
	query := `SELECT instance_id, zone_id, player_count, max_players, created_at, expires_at
	          FROM instances WHERE instance_id = $1`

	var inst Instance
	err := db.pool.QueryRow(ctx, query, instanceID).Scan(
		&inst.InstanceID, &inst.ZoneID, &inst.PlayerCount, &inst.MaxPlayers, &inst.CreatedAt, &inst.ExpiresAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &inst, nil
}

func (db *DB) ListInstances(ctx context.Context, zoneID string) ([]Instance, error) {
	query := `SELECT instance_id, zone_id, player_count, max_players, created_at, expires_at
	          FROM instances WHERE zone_id = $1 AND (expires_at IS NULL OR expires_at > NOW())
	          ORDER BY created_at DESC`

	rows, err := db.pool.Query(ctx, query, zoneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var instances []Instance
	for rows.Next() {
		var inst Instance
		err := rows.Scan(&inst.InstanceID, &inst.ZoneID, &inst.PlayerCount, &inst.MaxPlayers, &inst.CreatedAt, &inst.ExpiresAt)
		if err != nil {
			return nil, err
		}
		instances = append(instances, inst)
	}

	return instances, nil
}

func (db *DB) DeleteInstance(ctx context.Context, instanceID string) error {
	query := `DELETE FROM instances WHERE instance_id = $1`
	_, err := db.pool.Exec(ctx, query, instanceID)
	return err
}

func (db *DB) IncrementPlayerCount(ctx context.Context, instanceID string) error {
	query := `UPDATE instances SET player_count = player_count + 1 WHERE instance_id = $1`
	_, err := db.pool.Exec(ctx, query, instanceID)
	return err
}

func (db *DB) DecrementPlayerCount(ctx context.Context, instanceID string) error {
	query := `UPDATE instances SET player_count = GREATEST(player_count - 1, 0) WHERE instance_id = $1`
	_, err := db.pool.Exec(ctx, query, instanceID)
	return err
}

// Position operations
func (db *DB) UpdatePosition(ctx context.Context, playerID, zoneID, instanceID string, x, y, z float64) error {
	query := `INSERT INTO player_positions (player_id, zone_id, instance_id, x, y, z, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)
	          ON CONFLICT (player_id) DO UPDATE SET
	              zone_id = $2, instance_id = $3, x = $4, y = $5, z = $6, updated_at = $7`

	_, err := db.pool.Exec(ctx, query, playerID, zoneID, instanceID, x, y, z, time.Now())
	return err
}

func (db *DB) GetNearbyPlayers(ctx context.Context, zoneID, instanceID string, x, y, z, radius float64) ([]PlayerPosition, error) {
	query := `SELECT player_id, zone_id, instance_id, x, y, z, updated_at
	          FROM player_positions
	          WHERE zone_id = $1 AND instance_id = $2
	          AND SQRT(POW(x - $3, 2) + POW(y - $4, 2) + POW(z - $5, 2)) <= $6
	          AND updated_at > NOW() - INTERVAL '5 minutes'`

	rows, err := db.pool.Query(ctx, query, zoneID, instanceID, x, y, z, radius)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var positions []PlayerPosition
	for rows.Next() {
		var pos PlayerPosition
		err := rows.Scan(&pos.PlayerID, &pos.ZoneID, &pos.InstanceID, &pos.X, &pos.Y, &pos.Z, &pos.UpdatedAt)
		if err != nil {
			return nil, err
		}
		positions = append(positions, pos)
	}

	return positions, nil
}

// Weather operations
func (db *DB) GetWeather(ctx context.Context, zoneID string) (*Weather, error) {
	query := `SELECT zone_id, weather_type, intensity, updated_at
	          FROM weather WHERE zone_id = $1`

	var w Weather
	err := db.pool.QueryRow(ctx, query, zoneID).Scan(&w.ZoneID, &w.WeatherType, &w.Intensity, &w.UpdatedAt)
	if err == pgx.ErrNoRows {
		return &Weather{
			ZoneID:      zoneID,
			WeatherType: "clear",
			Intensity:   0.0,
			UpdatedAt:   time.Now(),
		}, nil
	}
	if err != nil {
		return nil, err
	}

	return &w, nil
}

func (db *DB) UpdateWeather(ctx context.Context, zoneID, weatherType string, intensity float64) error {
	query := `INSERT INTO weather (zone_id, weather_type, intensity, updated_at)
	          VALUES ($1, $2, $3, $4)
	          ON CONFLICT (zone_id) DO UPDATE SET
	              weather_type = $2, intensity = $3, updated_at = $4`

	_, err := db.pool.Exec(ctx, query, zoneID, weatherType, intensity, time.Now())
	return err
}
