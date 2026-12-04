CREATE DATABASE IF NOT EXISTS `explorer` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'explorer'@'%' IDENTIFIED BY 'explorer';
GRANT ALL PRIVILEGES ON `explorer`.* TO 'explorer'@'%';
