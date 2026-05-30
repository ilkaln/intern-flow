CREATE TYPE task_type_enum AS ENUM ('quiz', 'multiquiz', 'shortanswer', 'longanswer');


--MAIN EDU TABLES


CREATE TABLE IF NOT EXISTS tasks (
    task_id BIGINT PRIMARY KEY,
    creator_id BIGINT NOT NULL,
    name VARCHAR(128) NOT NULL,
    description TEXT,
    type task_type_enum NOT NULL,
    time_limit BIGINT NOT NULL DEFAULT 0,

    title VARCHAR(128) NOT NULL,
    content TEXT,
    condition TEXT NOT NULL,
    answer_data JSONB DEFAULT NULL,
    attachments JSONB NOT NULL DEFAULT '[]',
    creation_time TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_tracks_creator FOREIGN KEY (creator_id) REFERENCES users(user_id) ON DELETE RESTRICT,
    CONSTRAINT check_quiz_data_presence CHECK (
        ((type = 'quiz' OR type = 'multiquiz') AND answer_data IS NOT NULL) OR
        ((type != 'quiz' AND type != 'multiquiz') AND answer_data IS NULL)
    )
);

CREATE TABLE IF NOT EXISTS tracks (
    track_id BIGINT PRIMARY KEY,
    creator_id BIGINT NOT NULL,
    name VARCHAR(256) NOT NULL,
    description TEXT,
    attachments JSONB NOT NULL DEFAULT '[]',
    creation_time TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_tracks_creator FOREIGN KEY (creator_id) REFERENCES users(user_id) ON DELETE RESTRICT
);

CREATE TABLE IF NOT EXISTS courses (
    course_id BIGINT PRIMARY KEY,
    creator_id BIGINT NOT NULL,
    name VARCHAR(256) NOT NULL,
    description TEXT,
    attachments JSONB NOT NULL DEFAULT '[]',
    creation_time TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_сщгкыу_creator FOREIGN KEY (creator_id) REFERENCES users(user_id) ON DELETE RESTRICT
);


-- LINK TABLES

CREATE TABLE IF NOT EXISTS track_tasks (
    track_id BIGINT REFERENCES tracks(track_id) ON DELETE CASCADE,
    task_id BIGINT REFERENCES tasks(task_id) ON DELETE CASCADE,
    position INT NOT NULL,
    PRIMARY KEY (track_id, task_id)
);

CREATE TABLE IF NOT EXISTS course_tracks (
    course_id BIGINT REFERENCES courses(course_id) ON DELETE CASCADE,
    track_id BIGINT REFERENCES tracks(track_id) ON DELETE CASCADE,
    position INT NOT NULL,
    PRIMARY KEY (course_id, track_id)
);

CREATE TABLE IF NOT EXISTS deadlines (
    course_id BIGINT REFERENCES courses(course_id) ON DELETE CASCADE,
    task_id BIGINT REFERENCES tasks(task_id) ON DELETE CASCADE,
    deadline TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (course_id, task_id)
);

--INDEXES


CREATE INDEX IF NOT EXISTS idx_tracks_creator ON tracks(creator_id);
CREATE INDEX IF NOT EXISTS idx_tasks_track_task ON track_tasks(task_id);
CREATE INDEX IF NOT EXISTS idx_tracks_course_track ON course_tracks(track_id);

CREATE INDEX IF NOT EXISTS idx_courses_creator_id ON courses(creator_id);
