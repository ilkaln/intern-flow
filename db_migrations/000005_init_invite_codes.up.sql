CREATE TABLE IF NOT EXISTS invite_codes (
    code VARCHAR(32) PRIMARY KEY,
    creator_id BIGINT NOT NULL,
    course_id BIGINT NOT NULL,
    target_role user_role_enum NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    activations_left INT NOT NULL,
    CONSTRAINT check_activations CHECK (activations_left >= 0),
    CONSTRAINT fk_invite_codes_course_id FOREIGN KEY (course_id) REFERENCES courses(course_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS invite_activation_history (
    code VARCHAR(32) NOT NULL,
    user_id BIGINT NOT NULL,
    activated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (code, user_id),
    CONSTRAINT fk_activation_history_code FOREIGN KEY (code) REFERENCES invite_codes(code) ON DELETE CASCADE,
    CONSTRAINT fk_activation_history_user FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_invite_codes_course_id ON invite_codes(course_id);
CREATE INDEX IF NOT EXISTS idx_invite_codes_creator_id ON invite_codes(creator_id);