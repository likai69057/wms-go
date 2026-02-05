-- Migration: Fix location barcodes
-- Description: Generate barcodes for existing locations that don't have one
-- Format: LOC:{location_code}

-- Update all locations that have empty or NULL barcode
UPDATE locations 
SET barcode = CONCAT('LOC:', code)
WHERE barcode IS NULL OR barcode = '';

-- Verify the update
-- SELECT id, code, barcode FROM locations;
