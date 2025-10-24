BEGIN TRANSACTION;

CREATE TABLE IF NOT EXISTS services (
    service_id SERIAL PRIMARY KEY,
    service_name VARCHAR(255) NOT NULL UNIQUE,
    price INT NOT NULL
);

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE TABLE IF NOT EXISTS subscriptions (
	subscription_id SERIAL PRIMARY KEY,
	service_id INT NOT NULL REFERENCES services(service_id),
	price INT NOT NULL,
	user_id UUID NOT NULL,
	start_date DATE NOT NULL,
	end_date DATE
);

CREATE INDEX IF NOT EXISTS idx_subscriptions_dates 
ON subscriptions(start_date, end_date);

CREATE INDEX IF NOT EXISTS idx_subscriptions_user_dates 
ON subscriptions(user_id, start_date, end_date);

END TRANSACTION;