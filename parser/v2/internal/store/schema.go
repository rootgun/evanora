// Схема БД v2 (data/v2.db) — V2-SPEC §8.
// Базы v1 — docs/RECON §1: runs, jobs, orgs, matches, leads, errors,
// site_checks (как там); таблицы outcomes/sent_phones не переносятся.
// Изменения v2:
//   - orgs: UNIQUE(source, source_id) глобально (не per-run, §4) +
//     last_review_at TEXT NULL, branch_count INTEGER NULL;
//   - leads: UNIQUE(fingerprint) (§4) + last_review_at/branch_count/
//     socials_live/socials_checked; solvency REAL NOT NULL DEFAULT 0;
//     sent_to_tg/sent_at остаются в схеме, не заполняются (R11);
//   - matches: UNIQUE(yandex_org_id, twogis_org_id);
//   - jobs: схема v1 — UNIQUE(run_id, kind, source, ref) + idx_jobs_claim;
//   - site_checks: key TEXT PK (sha256(query)[:32], R1);
//   - social_checks: НОВАЯ (R12) — key TEXT PK = sha256(url)[:32],
//     status 'alive'|'dead'|'unchecked', checked_at TEXT;
//   - leads_quarantine: наш слой, схема = leads (включая новые поля).
package store

// schemaSQL — вся схема одним блоком; исполняется при каждом Open,
// все объекты IF NOT EXISTS — повторный Open идемпотентен.
const schemaSQL = `
CREATE TABLE IF NOT EXISTS runs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    city TEXT,
    status TEXT DEFAULT 'running',
    details_prepared INTEGER DEFAULT 0,
    started_at TEXT,
    finished_at TEXT,
    error TEXT
);

CREATE TABLE IF NOT EXISTS jobs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id INTEGER,
    kind TEXT,
    source TEXT,
    ref TEXT,
    payload TEXT DEFAULT '{}',
    state TEXT DEFAULT 'pending',
    attempts INTEGER DEFAULT 0,
    error TEXT,
    updated_at TEXT,
    UNIQUE(run_id, kind, source, ref)
);
CREATE INDEX IF NOT EXISTS idx_jobs_claim ON jobs(run_id, state, id);

CREATE TABLE IF NOT EXISTS orgs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id INTEGER,
    source TEXT,
    source_id TEXT,
    name TEXT,
    name_norm TEXT DEFAULT '',
    address TEXT DEFAULT '',
    address_norm TEXT DEFAULT '',
    district TEXT DEFAULT '',
    lat REAL DEFAULT 0,
    lon REAL DEFAULT 0,
    phones TEXT DEFAULT '[]',
    rubrics TEXT DEFAULT '[]',
    rating REAL DEFAULT 0,
    reviews INTEGER DEFAULT 0,
    has_site INTEGER DEFAULT 0,
    site_url TEXT DEFAULT '',
    card_url TEXT DEFAULT '',
    details_fetched INTEGER DEFAULT 0,
    fetched_at TEXT,
    socials TEXT DEFAULT '[]',
    bookings TEXT DEFAULT '[]',
    last_review_at TEXT,
    branch_count INTEGER,
    UNIQUE(source, source_id)
);

CREATE TABLE IF NOT EXISTS matches (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id INTEGER,
    yandex_org_id INTEGER,
    twogis_org_id INTEGER,
    confidence REAL,
    method TEXT,
    status TEXT,
    UNIQUE(yandex_org_id, twogis_org_id)
);
CREATE INDEX IF NOT EXISTS idx_matches_run ON matches(run_id);

CREATE TABLE IF NOT EXISTS leads (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id INTEGER,
    kind TEXT,
    name TEXT,
    niche TEXT DEFAULT '',
    categories TEXT DEFAULT '[]',
    address TEXT DEFAULT '',
    district TEXT DEFAULT '',
    phone TEXT DEFAULT '',
    socials TEXT DEFAULT '[]',
    bookings TEXT DEFAULT '[]',
    rating REAL,
    reviews INTEGER,
    site_yandex INTEGER,
    site_2gis INTEGER,
    yandex_url TEXT,
    twogis_url TEXT,
    confidence REAL,
    score REAL,
    value REAL,
    tier TEXT,
    why TEXT,
    has_phone INTEGER,
    fingerprint TEXT,
    sent_to_tg INTEGER,
    sent_at TEXT,
    created_at TEXT,
    solvency REAL NOT NULL DEFAULT 0,
    solvency_why TEXT DEFAULT '',
    last_review_at TEXT,
    branch_count INTEGER,
    socials_live INTEGER,
    socials_checked INTEGER,
    UNIQUE(fingerprint)
);
CREATE INDEX IF NOT EXISTS idx_leads_tier ON leads(run_id, tier, score);
CREATE INDEX IF NOT EXISTS idx_leads_tg ON leads(fingerprint, sent_to_tg);
CREATE INDEX IF NOT EXISTS idx_leads_run ON leads(run_id, kind, has_phone);

-- Карантин: наш слой (RECON §1), схема = leads включая новые поля v2 (§8).
CREATE TABLE IF NOT EXISTS leads_quarantine (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id INTEGER,
    kind TEXT,
    name TEXT,
    niche TEXT DEFAULT '',
    categories TEXT DEFAULT '[]',
    address TEXT DEFAULT '',
    district TEXT DEFAULT '',
    phone TEXT DEFAULT '',
    socials TEXT DEFAULT '[]',
    bookings TEXT DEFAULT '[]',
    rating REAL,
    reviews INTEGER,
    site_yandex INTEGER,
    site_2gis INTEGER,
    yandex_url TEXT,
    twogis_url TEXT,
    confidence REAL,
    score REAL,
    value REAL,
    tier TEXT,
    why TEXT,
    has_phone INTEGER,
    fingerprint TEXT,
    sent_to_tg INTEGER,
    sent_at TEXT,
    created_at TEXT,
    solvency REAL NOT NULL DEFAULT 0,
    solvency_why TEXT DEFAULT '',
    last_review_at TEXT,
    branch_count INTEGER,
    socials_live INTEGER,
    socials_checked INTEGER,
    UNIQUE(fingerprint)
);

CREATE TABLE IF NOT EXISTS errors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id INTEGER,
    stage TEXT,
    source TEXT,
    ref TEXT,
    message TEXT,
    created_at TEXT
);

CREATE TABLE IF NOT EXISTS site_checks (
    key TEXT PRIMARY KEY,
    query TEXT DEFAULT '',
    status TEXT,
    url TEXT DEFAULT '',
    checked_at TEXT
);

CREATE TABLE IF NOT EXISTS social_checks (
    key TEXT PRIMARY KEY,
    status TEXT,
    checked_at TEXT
);
`
