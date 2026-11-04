// Package sqlite runs ad-hoc SQL against a SQLite database file while
// refusing statements that delete data or reach outside the file. It uses the
// pure Go driver modernc.org/sqlite (no CGO).
//
// Every statement passed to Query or Exec is checked by CheckStatementOpen
// with the keywords the caller opened (Config.Open) first. Only statements led
// by an allowed keyword pass — SELECT, VALUES, WITH, EXPLAIN, read-only PRAGMA,
// INSERT, UPDATE, CREATE TABLE/INDEX/VIEW and ALTER TABLE. The deleting
// keywords DELETE, DROP, REPLACE (the statement and the OR REPLACE conflict
// clause, not the replace() function) and VACUUM are refused unless opened;
// ATTACH, DETACH, load_extension, CREATE TRIGGER, CREATE VIRTUAL TABLE, PRAGMA
// assignments and multi-statement input are always refused. Nothing is sent to
// the database when a statement is refused.
//
// Open never creates a missing database file unless Config.Create is set, and
// opens it read-only (SQLite mode=ro) when Config.ReadOnly is set.
package sqlite
