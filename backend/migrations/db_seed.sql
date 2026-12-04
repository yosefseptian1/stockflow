INSERT INTO products (id, sku, name, price, stock, is_active, created_at) VALUES
    (1,  'SKU-001', 'Mechanical Keyboard TKL',               850000,  25, TRUE,  now() - interval '7 days'),
    (2,  'SKU-002', 'Wireless Ergonomic Mouse',              420000,  40, TRUE,  now() - interval '7 days'),
    (3,  'SKU-003', '27-inch IPS Monitor 4K',               4250000,   8, TRUE,  now() - interval '6 days'),
    (4,  'SKU-004', 'USB-C Docking Station 8-in-1',          675000,   5, TRUE,  now() - interval '6 days'),
    (5,  'SKU-005', 'Webcam Full HD 1080p',                  540000,  18, TRUE,  now() - interval '5 days'),
    (6,  'SKU-006', 'Noise Cancelling Headset',             1350000,   3, TRUE,  now() - interval '5 days'),
    (7,  'SKU-007', 'Laptop Stand Aluminum',                 295000,  50, TRUE,  now() - interval '5 days'),
    (8,  'SKU-008', 'NVMe SSD 1TB Gen4',                    1490000,  12, TRUE,  now() - interval '4 days'),
    (9,  'SKU-009', 'HDMI 2.1 Braided Cable 2m',             135000,   0, TRUE,  now() - interval '4 days'),
    (10, 'SKU-010', 'Cat6 Ethernet Patch Cord 5m',            65000, 100, TRUE,  now() - interval '4 days'),
    (11, 'SKU-011', 'Portable SSD 500GB',                    890000,  10, TRUE,  now() - interval '3 days'),
    (12, 'SKU-012', 'Desk Mat XL Waterproof',                175000,  15, TRUE,  now() - interval '2 days'),
    (13, 'SKU-013', 'VGA to HDMI Adapter (Legacy)',           95000,   6, FALSE, now() - interval '10 days'),
    (14, 'SKU-014', 'Mini DisplayPort Cable (Discontinued)',  85000,   0, FALSE, now() - interval '12 days');

INSERT INTO sales_orders (id, customer, status, total, created_at, cancelled_at) VALUES
    (1, 'PT Maju Bersama',         'CREATED',    3800000, now() - interval '1 day',   NULL),
    (2, 'CV Teknologi Nusantara',  'CREATED',   11050000, now() - interval '5 hours', NULL),
    (3, 'Toko Komputer Sejahtera', 'CANCELLED',  1180000, now() - interval '2 days',  now() - interval '3 hours');

INSERT INTO sales_order_items (id, order_id, sku, qty, unit_price) VALUES
    (1, 1, 'SKU-001', 2,  850000),
    (2, 1, 'SKU-002', 5,  420000),
    (3, 2, 'SKU-001', 3,  850000),
    (4, 2, 'SKU-003', 2, 4250000),
    (5, 3, 'SKU-007', 4,  295000);

INSERT INTO stock_movements (id, product_id, type, qty, note, created_at) VALUES
    (1,  1,  'in',  30, 'Initial warehouse stock',         now() - interval '6 days'),
    (2,  2,  'in',  45, 'Initial warehouse stock',         now() - interval '6 days'),
    (3,  3,  'in',  10, 'Initial warehouse stock',         now() - interval '5 days'),
    (4,  4,  'in',   5, 'Initial warehouse stock',         now() - interval '5 days'),
    (5,  5,  'in',  18, 'Initial warehouse stock',         now() - interval '4 days'),
    (6,  6,  'in',   3, 'Restock supplier batch B',        now() - interval '2 hours'),
    (7,  7,  'in',  50, 'Initial warehouse stock',         now() - interval '4 days'),
    (8,  8,  'in',  12, 'Initial warehouse stock',         now() - interval '3 days'),
    (9,  9,  'in',   4, 'Initial warehouse stock',         now() - interval '3 days'),
    (10, 9,  'out',  4, 'Damaged items write-off',         now() - interval '1 day'),
    (11, 10, 'in', 100, 'Bulk cable shipment',             now() - interval '3 days'),
    (12, 11, 'in',  10, 'Initial warehouse stock',         now() - interval '12 hours'),
    (13, 13, 'in',   6, 'Legacy inventory audit',          now() - interval '9 days'),
    (14, 1,  'out',  2, 'Sales Order #1',                  now() - interval '1 day'),
    (15, 2,  'out',  5, 'Sales Order #1',                  now() - interval '1 day'),
    (16, 1,  'out',  3, 'Sales Order #2',                  now() - interval '5 hours'),
    (17, 3,  'out',  2, 'Sales Order #2',                  now() - interval '5 hours'),
    (18, 7,  'out',  4, 'Sales Order #3',                  now() - interval '2 days'),
    (19, 7,  'in',   4, 'Cancelled Sales Order #3',        now() - interval '3 hours');

SELECT setval(pg_get_serial_sequence('products', 'id'),          COALESCE(MAX(id), 1)) FROM products;
SELECT setval(pg_get_serial_sequence('sales_orders', 'id'),      COALESCE(MAX(id), 1)) FROM sales_orders;
SELECT setval(pg_get_serial_sequence('sales_order_items', 'id'), COALESCE(MAX(id), 1)) FROM sales_order_items;
SELECT setval(pg_get_serial_sequence('stock_movements', 'id'),   COALESCE(MAX(id), 1)) FROM stock_movements;