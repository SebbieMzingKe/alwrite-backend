CREATE TABLE articles (
    article_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES writers(user_id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES categories(category_id),
    title TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    content TEXT NOT NULL,
    ai_summary TEXT,
    locale TEXT NOT NULL DEFAULT 'en',
    country TEXT,
    city TEXT,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (
        status IN (
            'draft',
            'pending',
            'published',
            'rejected',
            'spam'
        )
    ),
    plagiarism_score NUMERIC(4, 3),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
); 

CREATE INDEX idx_articles_slug ON articles(slug);
CREATE INDEX idx_articles_user ON articles(user_id);
CREATE INDEX idx_articles_status ON articles(status)
WHERE status = 'published';
CREATE INDEX idx_articles_category ON articles(category_id, status);
CREATE INDEX idx_articles_locale ON articles(locale, country, city);

CREATE TABLE article_reads (
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    article_id UUID NOT NULL REFERENCES articles(article_id) ON DELETE CASCADE,
    read_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, article_id)
);

CREATE TABLE article_ratings (
    rating_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    article_id UUID NOT NULL REFERENCES articles(article_id) ON DELETE CASCADE,
    rater_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    score NUMERIC(3, 2) NOT NULL CHECK (
        score >= 0
        AND score <= 1
    ),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (article_id, rater_id)
);

CREATE INDEX idx_ratings_article ON article_ratings(article_id);

CREATE TABLE article_reports (
    report_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    article_id UUID NOT NULL REFERENCES articles(article_id) ON DELETE CASCADE,
    reporter_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    reason TEXT NOT NULL CHECK (
        reason IN (
            'spam',
            'plagiarism',
            'misinformation',
            'offensive',
            'other'
        )
    ),
    notes TEXT,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'reviewed', 'dismissed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (article_id, reporter_id)
);

CREATE TABLE plagiarism_checks (
    check_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    article_id UUID NOT NULL REFERENCES articles(article_id) ON DELETE CASCADE,
    matched_id UUID REFERENCES articles(article_id) ON DELETE
    SET NULL,
        similarity NUMERIC(4, 3) NOT NULL,
        checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE related_articles (
    article_id UUID NOT NULL REFERENCES articles(article_id) ON DELETE CASCADE,
    related_id UUID NOT NULL REFERENCES articles(article_id) ON DELETE CASCADE,
    score NUMERIC(4, 3) NOT NULL DEFAULT 0,
    PRIMARY KEY (article_id, related_id)
);