-- Create separate databases and users for each service.
-- Each service can only access its own database.

-- Auth service
CREATE USER auth_user WITH PASSWORD 'auth_secret';
CREATE DATABASE auth OWNER auth_user;
GRANT ALL PRIVILEGES ON DATABASE auth TO auth_user;

-- Catalog service
CREATE USER catalog_user WITH PASSWORD 'catalog_secret';
CREATE DATABASE catalog OWNER catalog_user;
GRANT ALL PRIVILEGES ON DATABASE catalog TO catalog_user;

-- Merchant service
CREATE USER merchant_user WITH PASSWORD 'merchant_secret';
CREATE DATABASE merchant OWNER merchant_user;
GRANT ALL PRIVILEGES ON DATABASE merchant TO merchant_user;

-- Media service
CREATE USER media_user WITH PASSWORD 'media_secret';
CREATE DATABASE media OWNER media_user;
GRANT ALL PRIVILEGES ON DATABASE media TO media_user;
