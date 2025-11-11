-- World Service Database Schema

CREATE TABLE IF NOT EXISTS zones (
    zone_id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    min_level INTEGER DEFAULT 1,
    max_level INTEGER DEFAULT 100,
    capacity INTEGER DEFAULT 100,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS instances (
    instance_id VARCHAR(50) PRIMARY KEY,
    zone_id VARCHAR(50) NOT NULL REFERENCES zones(zone_id),
    player_count INTEGER DEFAULT 0,
    max_players INTEGER DEFAULT 50,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS player_positions (
    player_id VARCHAR(50) PRIMARY KEY,
    zone_id VARCHAR(50) NOT NULL,
    instance_id VARCHAR(50) NOT NULL,
    x DOUBLE PRECISION DEFAULT 0,
    y DOUBLE PRECISION DEFAULT 0,
    z DOUBLE PRECISION DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS weather (
    zone_id VARCHAR(50) PRIMARY KEY REFERENCES zones(zone_id),
    weather_type VARCHAR(20) DEFAULT 'clear',
    intensity DOUBLE PRECISION DEFAULT 0.0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX idx_instances_zone ON instances(zone_id);
CREATE INDEX idx_instances_expires ON instances(expires_at);
CREATE INDEX idx_positions_zone_instance ON player_positions(zone_id, instance_id);
CREATE INDEX idx_positions_location ON player_positions(x, y, z);

-- Sample data
INSERT INTO zones (zone_id, name, description, min_level, max_level) VALUES
('central-warren', 'Central Warren', 'The starting zone for all rabbits', 1, 10),
('volcanic-wasteland', 'Volcanic Wasteland', 'Home of the Flame Titan', 20, 30),
('cosmic-sanctum', 'Cosmic Sanctum', 'Where Mirda resides', 40, 50);
