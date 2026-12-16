UPDATE products SET image = '';

ALTER TABLE products
MODIFY COLUMN image VARCHAR(255) NOT NULL;