CREATE TABLE IF NOT EXISTS drift_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider VARCHAR(50) NOT NULL DEFAULT 'github',
    drift_type VARCHAR(50) NOT NULL,
    external_user VARCHAR(255) NOT NULL,
    external_resource VARCHAR(255) NOT NULL,
    google_group_email VARCHAR(255),
    role_id UUID REFERENCES roles(id) ON DELETE SET NULL,
    application_id UUID REFERENCES applications(id) ON DELETE SET NULL,
    detected_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    remediation_status VARCHAR(50) NOT NULL DEFAULT 'pending',
    remediation_action VARCHAR(50),
    remediated_at TIMESTAMP,
    remediated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_drift_events_status ON drift_events(remediation_status);
CREATE INDEX idx_drift_events_detected_at ON drift_events(detected_at);
CREATE INDEX idx_drift_events_dedup ON drift_events(external_user, external_resource, remediation_status);
