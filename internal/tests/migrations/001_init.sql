-- +goose Up
-- SQL in section 'Up' is executed when this migration is applied

CREATE TABLE IF NOT EXISTS clients (
    id UUID PRIMARY KEY,
    login VARCHAR NOT NULL,
    age INT NOT NULL,
    location VARCHAR NOT NULL,
    gender VARCHAR NOT NULL
);
CREATE TABLE IF NOT EXISTS advertisers (
    id UUID PRIMARY KEY,
    name VARCHAR NOT NULL
);

CREATE TABLE IF NOT EXISTS campaigns (
    i SERIAL,
    id UUID PRIMARY KEY,
    advertiser_id UUID REFERENCES advertisers(id),
    image_url VARCHAR DEFAULT NULL,
    description TEXT DEFAULT NULL,
    impressions_limit INT NOT NULL,
    clicks_limit INT NOT NULL,
    impressions_count INT NOT NULL DEFAULT 0,
    clicks_count INT NOT NULL DEFAULT 0,
    cost_per_impression DECIMAL NOT NULL,
    cost_per_click DECIMAL NOT NULL ,
    ad_title VARCHAR NOT NULL,
    ad_text VARCHAR NOT NULL,
    start_date INT NOT NULL,
    end_date INT NOT NULL,
    targeting_gender VARCHAR DEFAULT NULL,
    targeting_age_from INT DEFAULT NULL,
    targeting_age_to INT DEFAULT NULL,
    targeting_location VARCHAR DEFAULT NULL,
    deleted_at TIMESTAMP DEFAULT NULL
);
CREATE TABLE IF NOT EXISTS displays (
    advertiser_id UUID REFERENCES advertisers(id),
    campaign_id UUID REFERENCES campaigns(id),
    client_id UUID REFERENCES clients(id),
    displayed_at INT NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS clicks (
    advertiser_id UUID REFERENCES advertisers(id),
    campaign_id UUID REFERENCES campaigns(id),
    client_id UUID REFERENCES clients(id),
    clicked_at INT NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS scores (
    advertiser_id UUID REFERENCES advertisers(id),
    client_id UUID REFERENCES clients(id),
    score INT NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS prices (
    advertiser_id UUID REFERENCES advertisers(id),
    campaign_id UUID REFERENCES campaigns(id),
    cost_per_impression DECIMAL NOT NULL DEFAULT 0,
    cost_per_click DECIMAL NOT NULL DEFAULT 0,
    date INT NOT NULL DEFAULT 0,
    impressions_count INT NOT NULL DEFAULT 0,
    clicks_count INT NOT NULL DEFAULT 0,
    spent_impressions DECIMAL NOT NULL DEFAULT 0,
    spent_clicks DECIMAL NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS days (
    id INT NOT NULL PRIMARY KEY DEFAULT 1,
    "current_date" INT NOT NULL
);
-- +goose Down
-- SQL in section 'Down' is executed when this migration is rolled back
DROP TABLE IF EXISTS scores;
DROP TABLE IF EXISTS displays;
DROP TABLE IF EXISTS  clicks;
DROP TABLE IF EXISTS days;
DROP TABLE IF EXISTS  prices;
DROP TABLE IF EXISTS  campaigns;
DROP TABLE IF EXISTS  advertisers;
DROP TABLE IF EXISTS clients;
-- Add DROP statements for the UP migration here