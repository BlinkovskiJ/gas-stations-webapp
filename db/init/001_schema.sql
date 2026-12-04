SET NAMES utf8mb4;

CREATE TABLE IF NOT EXISTS gas_stations (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    fuel_type VARCHAR(64) NOT NULL DEFAULT 'Пропан-бутан (СУГ)',
    latitude DECIMAL(10, 7) NOT NULL,
    longitude DECIMAL(10, 7) NOT NULL,
    address VARCHAR(255) NOT NULL,
    working_hours VARCHAR(120) NOT NULL,
    phone VARCHAR(40) NOT NULL,
    price DECIMAL(8, 2) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_gas_stations_fuel_type (fuel_type),
    INDEX idx_gas_stations_price (price),
    CONSTRAINT chk_gas_stations_lat CHECK (latitude BETWEEN -90.0000000 AND 90.0000000),
    CONSTRAINT chk_gas_stations_lng CHECK (longitude BETWEEN -180.0000000 AND 180.0000000),
    CONSTRAINT chk_gas_stations_price CHECK (price > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS station_events (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    event_type VARCHAR(64) NOT NULL,
    station_id BIGINT UNSIGNED NULL,
    station_name VARCHAR(120) NOT NULL,
    summary VARCHAR(255) NOT NULL,
    payload JSON NOT NULL,
    occurred_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_station_events_occurred (occurred_at DESC),
    INDEX idx_station_events_type (event_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
