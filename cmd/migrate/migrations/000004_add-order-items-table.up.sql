CREATE TABLE IF NOT EXISTS order_items (
  id INT UNSIGNED NOT NULL AUTO_INCREMENT,
  orderId INT UNSIGNED NOT NULL,
  productId INT UNSIGNED NOT NULL,
  quantity INT NOT NULL CHECK (quantity > 0),
  price BIGINT UNSIGNED NOT NULL CHECK (price > 0),

  PRIMARY KEY (id),
  FOREIGN KEY (orderId) REFERENCES orders (id),
  FOREIGN KEY (productId) REFERENCES products (id)
);