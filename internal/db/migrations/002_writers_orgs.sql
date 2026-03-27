CREATE TABLE writers (
    user_id UUID PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
    bio TEXT,
    country TEXT,
    city TEXT,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
); 

CREATE TABLE organizations (
    user_id   UUID PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
    bio       TEXT,
    website   TEXT,
    country   TEXT,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TYPE category_enum AS ENUM (
    'sports',
    'politics',
    'technology',
    'business',
    'entertainment',
    'health',
    'science',
    'education',
    'lifestyle'
);
-- CREATE TYPE category_enum AS ENUM (
--     'sports','politics','technology','business','entertainment',
--     'health','science','education','lifestyle','local','international'
-- );

CREATE TABLE categories (
    category_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    category_name category_enum UNIQUE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE writer_categories (
    user_id UUID NOT NULL REFERENCES writers(user_id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES categories(category_id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, category_id)
);

CREATE TABLE writer_scores (
    user_id UUID PRIMARY KEY REFERENCES writers(user_id) ON DELETE CASCADE,
    avg_rating NUMERIC(4, 3) NOT NULL DEFAULT 0,
    article_count INT NOT NULL DEFAULT 0,
    read_count INT NOT NULL DEFAULT 0,
    activity_score NUMERIC(6, 2) NOT NULL DEFAULT 0,
    composite_score NUMERIC(6, 2) NOT NULL DEFAULT 0,
    last_calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);