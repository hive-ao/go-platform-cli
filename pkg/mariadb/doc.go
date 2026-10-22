// Package mariadb provides a MariaDB client that runs ad-hoc SQL while
// refusing destructive statements. Every statement passed to Query or Exec is
// checked by CheckStatement first; DELETE, DROP and TRUNCATE keywords,
// MariaDB executable comments and multi-statement input are rejected before
// anything is sent to the server.
package mariadb
