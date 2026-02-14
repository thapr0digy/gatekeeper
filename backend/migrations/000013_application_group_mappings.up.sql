CREATE TABLE application_group_mappings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    google_group_email VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(application_id, role_id)
);

CREATE INDEX idx_application_group_mappings_app_role ON application_group_mappings(application_id, role_id);
CREATE INDEX idx_application_group_mappings_group_email ON application_group_mappings(google_group_email);
