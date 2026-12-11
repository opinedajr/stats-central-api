ALTER TABLE tournaments
  CHANGE COLUMN sofascore_id provider_id INT(11) DEFAULT NULL,
  CHANGE COLUMN sofascore_season_id provider_season_id INT(11) DEFAULT NULL,
  DROP COLUMN sokkerpro_id,
  DROP COLUMN playscores_id;

ALTER TABLE tournaments
  DROP INDEX sofascore_id,
  ADD UNIQUE KEY provider_id (provider_id);

ALTER TABLE teams
  CHANGE COLUMN sofascore_id provider_id INT(11) DEFAULT NULL,
  DROP COLUMN sokkerpro_id;

ALTER TABLE teams
  DROP INDEX sofascore_id,
  ADD KEY provider_id (provider_id);

ALTER TABLE jogos
  CHANGE COLUMN sofascore_id provider_id INT(11) DEFAULT NULL;

ALTER TABLE jogos
  DROP INDEX sofascore_id,
  ADD KEY provider_id (provider_id);
