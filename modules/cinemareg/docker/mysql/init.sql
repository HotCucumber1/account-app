CREATE DATABASE IF NOT EXISTS `cinemareg` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'cinemareg'@'%' IDENTIFIED BY 'cinemareg';
GRANT ALL PRIVILEGES ON `cinemareg`.* TO 'cinemareg'@'%';
