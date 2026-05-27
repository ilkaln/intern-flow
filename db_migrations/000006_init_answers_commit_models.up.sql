CREATE TYPE answer_status_enum AS ENUM (
    'not_started',
    'in_progress',
    'under_review',
    'needs_updates',
    'completed'
);

CREATE TABLE IF NOT EXISTS answers (
    user_id BIGINT REFERENCES users(user_id) ON DELETE CASCADE,
    task_id BIGINT REFERENCES tasks(task_id) ON DELETE CASCADE,
    course_id BIGINT REFERENCES courses(course_id) ON DELETE CASCADE,
    status answer_status_enum NOT NULL DEFAULT 'not_started',
    quiz_answer JSONB, 
    text_answer TEXT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, task_id, course_id)
);

CREATE TABLE IF NOT EXISTS answer_history (
    history_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    task_id BIGINT NOT NULL,
    course_id BIGINT NOT NULL,
    author_id BIGINT REFERENCES users(user_id) ON DELETE SET NULL, 
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
);

CREATE INDEX IF NOT EXISTS idx_answers_user_course_status ON answers(user_id, course_id, status);

CREATE INDEX IF NOT EXISTS idx_answers_task_status ON answers(task_id) WHERE status = 'under_review';

CREATE INDEX IF NOT EXISTS idx_answer_history_main ON answer_history(user_id, course_id, task_id, created_at DESC);