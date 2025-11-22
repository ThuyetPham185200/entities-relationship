-- Create replication user
CREATE ROLE replicator WITH REPLICATION LOGIN PASSWORD 'erdp@ss';

-- Grant access to erddb
GRANT CONNECT ON DATABASE erddb TO replicator;

-- Switch to erddb before creating publication
\c erddb;
CREATE PUBLICATION erddb_pub FOR ALL TABLES;

-- Grant access to wikidb
GRANT CONNECT ON DATABASE wikidb TO replicator;

-- Switch to wikidb before creating publication
\c wikidb;
CREATE PUBLICATION wikidb_pub FOR ALL TABLES;
