package site

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenDBCreatesSchemaAndPragmas(t *testing.T) {
	db, err := OpenDB(filepath.Join(t.TempDir(), "schema.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for _, table := range []string{"users", "sessions", "chat_messages", "rfq_requests", "trainer_applications", "contact_messages"} {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&n); err != nil || n != 1 {
			t.Errorf("table %s missing (n=%d, err=%v)", table, n, err)
		}
	}

	var fk int
	var mode string
	db.QueryRow(`PRAGMA foreign_keys`).Scan(&fk)
	db.QueryRow(`PRAGMA journal_mode`).Scan(&mode)
	if fk != 1 || mode != "wal" {
		t.Errorf("foreign_keys=%d journal_mode=%q, want 1 and wal", fk, mode)
	}

	// New users default to the free plan; email is unique.
	if _, err := db.Exec(`INSERT INTO users (name, email, password_hash) VALUES ('A', 'a@example.com', 'x')`); err != nil {
		t.Fatal(err)
	}
	var plan string
	db.QueryRow(`SELECT plan FROM users WHERE email='a@example.com'`).Scan(&plan)
	if plan != "free" {
		t.Errorf("plan = %q, want free", plan)
	}
	if _, err := db.Exec(`INSERT INTO users (name, email, password_hash) VALUES ('B', 'a@example.com', 'x')`); err == nil {
		t.Error("duplicate email accepted")
	}
	// Sessions need a real user (foreign keys on).
	if _, err := db.Exec(`INSERT INTO sessions (token, user_id, expires_at) VALUES ('t', 999, '2030-01-01 00:00:00')`); err == nil {
		t.Error("session for missing user accepted")
	}
}

func TestOpenDBIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "with space & more", "again.db")
	os.MkdirAll(filepath.Dir(path), 0o755)
	for range 2 {
		db, err := OpenDB(path)
		if err != nil {
			t.Fatal(err)
		}
		db.Close()
	}
}

func TestMigrateBackfillsOneSessionPerThreadOnce(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "old.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// The database as it was before sessions: chat_messages has no session_id.
	old := `CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT, password_hash TEXT, plan TEXT, created_at TEXT, is_admin INTEGER NOT NULL DEFAULT 0);
		CREATE TABLE chat_messages (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER NOT NULL, bot TEXT NOT NULL, role TEXT NOT NULL, content TEXT NOT NULL, created_at TEXT NOT NULL);
		CREATE TABLE chat_sessions (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, bot TEXT NOT NULL, created_at TEXT NOT NULL);
		INSERT INTO users (id) VALUES (1), (2);
		INSERT INTO chat_messages (user_id, bot, role, content, created_at) VALUES
			(1, 'hr', 'user', 'a', '2026-03-01 01:00:00'), (1, 'hr', 'assistant', 'b', '2026-03-01 01:00:05'), (1, 'hr', 'user', 'c', '2026-03-05 01:00:00'),
			(1, 'stres', 'user', 'd', '2026-03-02 01:00:00'), (2, 'hr', 'user', 'e', '2026-03-03 01:00:00');`
	if _, err := db.Exec(old); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second run must change nothing
		if err := migrate(db); err != nil {
			t.Fatal(err)
		}
		var sessions, orphans, hr1 int
		db.QueryRow(`SELECT COUNT(*) FROM chat_sessions`).Scan(&sessions)
		db.QueryRow(`SELECT COUNT(*) FROM chat_messages WHERE session_id IS NULL`).Scan(&orphans)
		db.QueryRow(`SELECT COUNT(*) FROM chat_messages m JOIN chat_sessions s ON s.id = m.session_id
			WHERE s.user_id = 1 AND s.bot = 'hr' AND m.user_id = 1 AND m.bot = 'hr' AND s.created_at = '2026-03-01 01:00:00'`).Scan(&hr1)
		if sessions != 3 || orphans != 0 || hr1 != 3 {
			t.Fatalf("sessions = %d, messages without a session = %d, messages in user 1's hr session = %d; want 3, 0, 3", sessions, orphans, hr1)
		}
	}
}

func TestMigrateRenamesDailyQuestionsToMonthlyAndKeepsValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.Exec(`CREATE TABLE plans (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, price_sen INTEGER NOT NULL,
		daily_questions INTEGER NOT NULL DEFAULT 0, days INTEGER NOT NULL, bcl_link TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 1, sort INTEGER NOT NULL DEFAULT 0);
		INSERT INTO plans (name, price_sen, daily_questions, days) VALUES ('Lama', 9900, 20, 365)`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	for range 2 { // the second open must change nothing
		db, err := OpenDB(path)
		if err != nil {
			t.Fatal(err)
		}
		var n int
		if err := db.QueryRow(`SELECT monthly_questions FROM plans WHERE name = 'Lama'`).Scan(&n); err != nil || n != 20 {
			t.Fatalf("monthly_questions = %d, err %v; want 20", n, err)
		}
		if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('plans') WHERE name = 'daily_questions'`).Scan(&n); err != nil || n != 0 {
			t.Fatalf("daily_questions still there: %d, %v", n, err)
		}
		db.Close()
	}
}

func TestMigrateAddsFreeBotAndLeavesExistingUsersUnrestricted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	// users as it was before free_bot.
	if _, err := old.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, email TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL,
		plan TEXT NOT NULL DEFAULT 'free', created_at TEXT NOT NULL DEFAULT (datetime('now')), is_admin INTEGER NOT NULL DEFAULT 0);
		INSERT INTO users (name, email, password_hash) VALUES ('Lama', 'lama@example.com', 'x')`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	for range 2 { // the second open must change nothing
		db, err := OpenDB(path)
		if err != nil {
			t.Fatal(err)
		}
		var free sql.NullString
		if err := db.QueryRow(`SELECT free_bot FROM users WHERE email = 'lama@example.com'`).Scan(&free); err != nil || free.Valid {
			t.Fatalf("free_bot = %v, err %v; want NULL", free, err)
		}
		db.Close()
	}
}
