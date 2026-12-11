ALTER TABLE jogos
  CHANGE COLUMN provider_id sofascore_id INT(11) DEFAULT NULL;

ALTER TABLE jogos
  DROP INDEX provider_id,
  ADD KEY sofascore_id (sofascore_id);

ALTER TABLE teams
  DROP INDEX provider_id,
  ADD KEY sofascore_id (sofascore_id);

ALTER TABLE teams
  CHANGE COLUMN provider_id sofascore_id INT(11) DEFAULT NULL,
  ADD COLUMN sokkerpro_id INT(11) DEFAULT NULL,
  ADD KEY sokkerpro_id (sokkerpro_id);

ALTER TABLE tournaments
  DROP INDEX provider_id,
  ADD UNIQUE KEY sofascore_id (sofascore_id);

ALTER TABLE tournaments
  CHANGE COLUMN provider_id sofascore_id INT(11) DEFAULT NULL,
  CHANGE COLUMN provider_season_id sofascore_season_id INT(11) DEFAULT NULL,
  ADD COLUMN sokkerpro_id INT(11) DEFAULT NULL,
  ADD COLUMN playscores_id INT(11) DEFAULT NULL,
  ADD UNIQUE KEY sokkerpro_id (sokkerpro_id);
