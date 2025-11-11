# World Service

Go + PostgreSQL service for zone management, instance orchestration, and world state in the RABBIT game.

## Features

- **Zone Management**: Define and manage game zones with level requirements
- **Instance Orchestration**: Dynamic instance creation for dungeons/zones
- **Player Positioning**: Track player positions in 3D space
- **Weather Systems**: Dynamic weather per zone
- **Event Integration**: NATS event bus integration

## Technology

- **Go** - Fast HTTP server, excellent concurrency
- **PostgreSQL** - Persistent world state, spatial queries
- **NATS** - Event streaming for world events

## API Endpoints

### Zones
- `GET /api/v1/zones` - List all zones
- `GET /api/v1/zones/:zone_id` - Get zone details
- `POST /api/v1/zones/:zone_id/enter` - Player enters zone
- `POST /api/v1/zones/:zone_id/leave` - Player leaves zone

### Instances
- `GET /api/v1/instances?zone_id=<id>` - List instances
- `POST /api/v1/instances/create` - Create new instance
- `GET /api/v1/instances/:instance_id` - Get instance
- `DELETE /api/v1/instances/:instance_id` - Delete instance

### Positions
- `POST /api/v1/positions/update` - Update player position
- `GET /api/v1/positions/nearby` - Get nearby players

### Weather
- `GET /api/v1/weather/:zone_id` - Get zone weather
- `POST /api/v1/weather/:zone_id/update` - Update weather

## Setup

```bash
# Set up database
psql -U postgres -f schema.sql

# Run service
go run cmd/server/main.go
```

## Environment Variables

- `PORT=8006`
- `DATABASE_URL=postgres://postgres:postgres@localhost:5432/rabbit_world`
- `NATS_URL=nats://localhost:4222`

## License

Proprietary - RABBIT Game
