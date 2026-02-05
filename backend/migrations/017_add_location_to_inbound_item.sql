-- Migration: Add location_id to inbound_order_items
-- Description: Allow specifying target location when creating inbound order items

-- Add location_id column to inbound_order_items table
ALTER TABLE inbound_order_items ADD COLUMN location_id BIGINT UNSIGNED NULL AFTER production_date;

-- Add index for location_id
CREATE INDEX idx_inbound_order_items_location_id ON inbound_order_items(location_id);

-- Add foreign key constraint (optional, depends on your database setup)
-- ALTER TABLE inbound_order_items ADD CONSTRAINT fk_inbound_items_location FOREIGN KEY (location_id) REFERENCES locations(id);
