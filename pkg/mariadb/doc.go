// Package mariadb provides a MariaDB client that runs ad-hoc SQL while
// refusing destructive statements. Every statement passed to Query or Exec is
// checked by CheckStatement first; only statements led by an allowed keyword
// (SELECT, SHOW, DESC, DESCRIBE, EXPLAIN, WITH … SELECT, VALUES, HELP, INSERT,
// UPDATE) pass, and DELETE, DROP, TRUNCATE, EXECUTE, PREPARE, CALL, OUTFILE and
// DUMPFILE tokens, MariaDB executable comments and multi-statement input are
// rejected before anything is sent to the server.
package mariadb
