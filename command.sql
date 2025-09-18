SELECT * FROM customer;

CREATE TABLE customer(
    id VARCHAR(100) NOT NULL PRIMARY KEY,
    name VARCHAR(100) NOT NULL
)ENGINE=InnoDB;

CREATE TABLE users(
    id VARCHAR(100) NOT NULL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100),
    balance INT DEFAULT 0,
    rating DOUBLE DEFAULT 0.0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    birth_date DATE,
    married BOOLEAN DEFAULT FALSE
)ENGINE=InnoDB;

INSERT INTO users(id, name, email, balance, rating, birth_date, married)
VALUES ('1', 'Budi', 'budi@gmail.com', 10000, 5.5, '2000-10-10', true),
       ('2', 'Beni', 'beni@gmail.com', 11000, 5.5, '2000-10-10', true),
       ('3', 'Drian', 'drian@gmail.com', 12000, 5.5, '2000-10-10', true);

CREATE TABLE members(
    username VARCHAR(100),
    password VARCHAR(100)
)ENGINE=InnoDB;

INSERT INTO members(username, password) VALUE ('admin', 'admin');
SELECT * FROM members;

CREATE TABLE comments(
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY ,
    email VARCHAR(100),
    comment VARCHAR(100)
)ENGINE=InnoDB;