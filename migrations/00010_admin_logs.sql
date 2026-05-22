-- +goose Up

CREATE TABLE admin_audit_logs (
    id BIGSERIAL PRIMARY KEY,
    admin_id INT NOT NULL,              
    action_type VARCHAR(100) NOT NULL,  
    entity_id INT NOT NULL,             
    entity_type VARCHAR(50) NOT NULL,   
    old_values JSONB DEFAULT NULL,      
    new_values JSONB DEFAULT NULL,      
    reason TEXT DEFAULT NULL,           
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_admin_audit_logs_admin_id ON admin_audit_logs(admin_id);
CREATE INDEX idx_admin_audit_logs_entity ON admin_audit_logs(entity_type, entity_id);

-- +goose Down
