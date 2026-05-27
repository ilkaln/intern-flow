CREATE TYPE user_role_enum AS ENUM ('intern', 'mentor', 'spectator');

CREATE TABLE IF NOT EXISTS admins (
    user_id BIGINT REFERENCES users(user_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS course_users (
    course_id BIGINT REFERENCES courses(course_id) ON DELETE CASCADE,
    user_id BIGINT REFERENCES users(user_id) ON DELETE CASCADE,
    user_role user_role_enum,
    PRIMARY KEY (course_id, user_id)
);

CREATE TABLE IF NOT EXISTS course_mentor_interns (
    course_id BIGINT REFERENCES courses(course_id) ON DELETE CASCADE,
    mentor_id BIGINT REFERENCES users(user_id) ON DELETE CASCADE,
    intern_id BIGINT REFERENCES users(user_id) ON DELETE CASCADE,
    PRIMARY KEY (course_id, intern_id, mentor_id)
);

CREATE INDEX IF NOT EXISTS idx_course_users_user_role ON course_users(user_id, user_role);

CREATE INDEX IF NOT EXISTS idx_tasks_course_id ON tasks(course_id);

CREATE INDEX IF NOT EXISTS idx_course_mentor_interns_mentor ON course_mentor_interns(course_id, mentor_id);

CREATE INDEX IF NOT EXISTS idx_course_mentor_interns_intern ON course_mentor_interns(course_id, intern_id);