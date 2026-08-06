CREATE DATABASE IF NOT EXISTS family_photos DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE family_photos;

CREATE TABLE families (
    id          VARCHAR(26) NOT NULL PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    invite_code VARCHAR(20) NOT NULL,
    created_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by  VARCHAR(26) NOT NULL,
    UNIQUE KEY `invite_code` (`invite_code`),
    KEY `idx_invite_code` (`invite_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE users (
    id            VARCHAR(26) NOT NULL PRIMARY KEY,
    family_id     VARCHAR(26) DEFAULT NULL,
    name          VARCHAR(100) NOT NULL,
    email         VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY `email` (`email`),
    KEY `idx_family_id` (`family_id`),
    KEY `idx_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE albums (
    id             VARCHAR(26) NOT NULL PRIMARY KEY,
    family_id      VARCHAR(26) NOT NULL,
    name           VARCHAR(200) NOT NULL,
    description    TEXT,
    cover_photo_id VARCHAR(26) DEFAULT NULL,
    created_by     VARCHAR(26) DEFAULT NULL,
    created_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    KEY `idx_family_id` (`family_id`),
    CONSTRAINT `albums_ibfk_1` FOREIGN KEY (`family_id`) REFERENCES `families` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE photos (
    id              VARCHAR(26) NOT NULL PRIMARY KEY,
    album_id        VARCHAR(26) NOT NULL,
    uploader_id     VARCHAR(26) NOT NULL,
    original_name   VARCHAR(255) NOT NULL,
    file_name       VARCHAR(255) NOT NULL,
    mime_type       VARCHAR(50) NOT NULL,
    file_size       BIGINT NOT NULL,
    width           INT NOT NULL DEFAULT 0,
    height          INT NOT NULL DEFAULT 0,
    thumb_200_path  VARCHAR(255) NOT NULL DEFAULT '',
    thumb_800_path  VARCHAR(255) NOT NULL DEFAULT '',
    created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY `idx_album_id` (`album_id`),
    KEY `idx_uploader_id` (`uploader_id`),
    CONSTRAINT `photos_ibfk_1` FOREIGN KEY (`album_id`) REFERENCES `albums` (`id`) ON DELETE CASCADE,
    CONSTRAINT `photos_ibfk_2` FOREIGN KEY (`uploader_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;