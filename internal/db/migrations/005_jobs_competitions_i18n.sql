CREATE TABLE organization_jobs (
    job_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations(user_id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    category TEXT NOT NULL CHECK (category IN ('internship','job','contract','freelance')),
    category_id UUID REFERENCES categories(category_id),
    duration TEXT,
    min_articles INT NOT NULL DEFAULT 10,
    min_score NUMERIC(6, 2) NOT NULL DEFAULT 0,
    min_sub_tier TEXT,
    is_open BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
); 

CREATE TABLE organization_job_requirements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES organization_jobs(job_id) ON DELETE CASCADE,
    requirement TEXT NOT NULL,
    description TEXT
);

CREATE TABLE writer_experience (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES writers(user_id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES organizations(user_id),
    job_id UUID REFERENCES organization_jobs(job_id),
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ,
    summary TEXT
);

CREATE TABLE competitions (
    competition_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    topic TEXT NOT NULL,
    description TEXT,
    category_id UUID REFERENCES categories(category_id),
    start_at TIMESTAMPTZ NOT NULL,
    end_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'upcoming' CHECK (
        status IN ('upcoming', 'active', 'closed', 'announced')
    ),
    winner_id UUID REFERENCES writers(user_id),
    point_reward INT NOT NULL DEFAULT 10,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_comp_status ON competitions(status, end_at);

CREATE TABLE competition_entries (
    entry_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    competition_id UUID NOT NULL REFERENCES competitions(competition_id) ON DELETE CASCADE,
    writer_id UUID NOT NULL REFERENCES writers(user_id) ON DELETE CASCADE,
    article_id UUID REFERENCES articles(article_id),
    score NUMERIC(6, 2) NOT NULL DEFAULT 0,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (competition_id, writer_id)
);

CREATE TABLE writer_points (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES writers(user_id) ON DELETE CASCADE,
    delta INT NOT NULL,
    reason TEXT NOT NULL,
    ref_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_points_user ON writer_points(user_id);

CREATE TABLE i18n_strings (
    key TEXT NOT NULL,
    locale TEXT NOT NULL,
    value TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (key, locale)
);

CREATE TABLE regions (
    region_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    country TEXT NOT NULL,
    city TEXT,
    timezone TEXT NOT NULL,
    locale TEXT NOT NULL DEFAULT 'en',
    UNIQUE (country, city)
);

CREATE TABLE user_locales (
    user_id UUID PRIMARY KEY REFERENCES users(user_id) ON DELETE CASCADE,
    locale TEXT NOT NULL DEFAULT 'en',
    country TEXT,
    city TEXT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);