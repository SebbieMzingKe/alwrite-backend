CREATE TABLE subscription_plans (
    subscription_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    amount NUMERIC(12, 2) NOT NULL,
    discount NUMERIC(5, 2) NOT NULL DEFAULT 30,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
); 

CREATE TABLE subscription_perks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_id UUID NOT NULL REFERENCES subscription_plans(subscription_id) ON DELETE CASCADE,
    perk TEXT NOT NULL
);


CREATE TABLE writer_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES writers(user_id) ON DELETE CASCADE,
    subscription_id UUID NOT NULL REFERENCES subscription_plans(subscription_id),
    start_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    end_date TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'expired', 'cancelled'))
);

CREATE INDEX idx_wsub_user ON writer_subscriptions(user_id, status);


CREATE TABLE subscription_payments (
    payment_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    subscription_id UUID NOT NULL REFERENCES subscription_plans(subscription_id),
    amount NUMERIC(12, 2) NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('paid', 'pending', 'failed', 'refunded')),
    payment_type TEXT NOT NULL DEFAULT 'mpesa' CHECK (payment_type IN ('mpesa', 'card', 'bank')),
    ref_no TEXT,
    mpesa_checkout TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payment_user ON subscription_payments(user_id);
CREATE INDEX idx_payment_ref ON subscription_payments(ref_no)
WHERE ref_no IS NOT NULL;


CREATE TABLE payment_methods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    bank TEXT NOT NULL,
    account_no TEXT NOT NULL,
    account_name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);