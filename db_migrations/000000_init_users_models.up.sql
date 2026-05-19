CREATE TYPE user_role_enum AS ENUM ('admin', 'mentor', 'spectator', 'intern');

CREATE TABLE IF NOT EXISTS users (
    user_id BIGINT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(50) NOT NULL,
    surname VARCHAR(50) NOT NULL,
    role user_role_enum NOT NULL DEFAULT 'intern',
    email VARCHAR(100) NOT NULL UNIQUE,
    registration_time TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS interns_mentor (
    intern_id BIGINT REFERENCES users(user_id) ON DELETE CASCADE,
    mentor_id BIGINT REFERENCES users(user_id) ON DELETE CASCADE,
    PRIMARY KEY (mentor_id, intern_id)
);


CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_mentor_interns_intern ON mentor_interns(intern_id);

