CREATE DATABASE gallery_app;

USE gallery_app;

CREATE TABLE galleries (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(100),
  description TEXT,
  date DATE,
  image VARCHAR(255)
);