CREATE TABLE schedules (
    appType TEXT,
    instanceId TEXT,

    message BLOB,
    trigger_at TIMESTAMP,

    PRIMARY KEY (appType, instanceId)
);
