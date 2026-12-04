package render

import (
	"reflect"
	"testing"
	"testing/fstest"
)

func TestSQLFromFS(t *testing.T) {
	files := fstest.MapFS{
		"templates/test.sql": {
			Data: []byte(`
CREATE TABLE users (
        id INTEGER
);

INSERT INTO users VALUES (1);
`),
		},
	}

	got := sqlFromFS(files, "templates/test.sql", nil)

	want := []string{
		"CREATE TABLE users ( id INTEGER )",
		"INSERT INTO users VALUES (1)",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestSQLFromFSIgnoresComments(t *testing.T) {
	files := fstest.MapFS{
		"templates/comments.sql": {
			Data: []byte(`
-- Created by gd-tools - do not edit.

CREATE DATABASE IF NOT EXISTS test_db
        CHARACTER SET utf8mb4
        COLLATE utf8mb4_general_ci;

# Create database user.
CREATE USER IF NOT EXISTS 'test_db'@'172.30.0.%'
        IDENTIFIED BY 'secret';

-- Grant access to the database.
GRANT ALL PRIVILEGES ON test_db.*
        TO 'test_db'@'172.30.0.%';
`),
		},
	}

	got := sqlFromFS(files, "templates/comments.sql", nil)

	want := []string{
		"CREATE DATABASE IF NOT EXISTS test_db CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci",
		"CREATE USER IF NOT EXISTS 'test_db'@'172.30.0.%' IDENTIFIED BY 'secret'",
		"GRANT ALL PRIVILEGES ON test_db.* TO 'test_db'@'172.30.0.%'",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestSQLFromFSPanicsOnUnterminatedStatement(t *testing.T) {
	files := fstest.MapFS{
		"templates/broken.sql": {
			Data: []byte(`
CREATE TABLE users (
        id INTEGER
)
`),
		},
	}

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()

	_ = sqlFromFS(files, "templates/broken.sql", nil)
}

func TestSQLFromFSPanicsOnMissingTemplate(t *testing.T) {
	files := fstest.MapFS{}

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()

	_ = sqlFromFS(files, "templates/missing.sql", nil)
}
