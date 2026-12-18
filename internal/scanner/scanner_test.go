package scanner

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestScanUsesDatabaseOnlyForLocalFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "local.jpg")
	for _, file := range []string{path, filepath.Join(dir, "unmatched.mov")} {
		if err := os.WriteFile(file, []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	dbPath := filepath.Join(dir, "chat.db")
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
 CREATE TABLE message(date INTEGER);
 CREATE TABLE chat(chat_identifier TEXT);
 CREATE TABLE chat_message_join(message_id,chat_id);
 CREATE TABLE message_attachment_join(message_id,attachment_id);
 CREATE TABLE attachment(filename TEXT);
 INSERT INTO message VALUES(1000000000);
 INSERT INTO chat VALUES('example');
 INSERT INTO chat_message_join VALUES(1,1);
 INSERT INTO message_attachment_join VALUES(1,1),(1,2);
 INSERT INTO attachment VALUES(?),(?);`, path, filepath.Join(dir, "deleted.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(dir, dbPath).Scan()
	if err != nil {
		t.Fatal(err)
	}
	if r.Error != nil || len(r.Attachments) != 2 || r.TotalCount != 2 || r.TotalSize != 8 || r.DBCount != 1 {
		t.Fatalf("%+v", r)
	}
	if a := r.Attachments[0]; a.Path != path || a.ChatIdentifier != "example" || a.MessageDate.IsZero() {
		t.Fatal(a)
	}
	if r.Attachments[1].Filename != "unmatched.mov" {
		t.Fatal(r.Attachments)
	}
}

func TestGroupSender(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chat.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`
 CREATE TABLE message(date,handle_id,is_from_me);
 CREATE TABLE handle(id);
 CREATE TABLE chat(chat_identifier);
 CREATE TABLE chat_message_join(message_id,chat_id);
 CREATE TABLE message_attachment_join(message_id,attachment_id);
 CREATE TABLE attachment(filename);
 INSERT INTO handle VALUES('sender');
 INSERT INTO message VALUES(1000000000,1,0),(2000000000,0,1);
 INSERT INTO chat VALUES('group');
 INSERT INTO chat_message_join VALUES(1,1),(2,1);
 INSERT INTO message_attachment_join VALUES(1,1),(2,2);
 INSERT INTO attachment VALUES('a.jpg'),('b.jpg');`)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := New("", path).queryDatabase()
	if err != nil || len(rows) != 2 || rows[0].Sender != "sender" || rows[1].Sender != "Me" {
		t.Fatal(rows, err)
	}
}
