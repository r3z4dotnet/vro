package db_helpers

var Schema string = `

CREATE TABLE IF NOT EXISTS projects (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    name             TEXT    NOT NULL,
    gitSourceLink    TEXT    NOT NULL,
    setupCommand     TEXT    NOT NULL,
    runCommand       TEXT    NOT NULL,
    autoDeployRegex  TEXT    NOT NULL
);

`
