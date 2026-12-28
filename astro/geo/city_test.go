package geo

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"

	_ "modernc.org/sqlite"
)

func openTestCityDB(t *testing.T) *DB {
	t.Helper()
	dir := t.TempDir()
	databasePath := filepath.Join(dir, "cities.db")

	sqlDB, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatalf("open temporary SQLite database: %v", err)
	}

	_, err = sqlDB.Exec(`
		CREATE TABLE cities (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			name_ascii TEXT NOT NULL DEFAULT '',
			name_en TEXT NOT NULL DEFAULT '',
			name_ru TEXT NOT NULL DEFAULT '',
			country_code TEXT NOT NULL DEFAULT '',
			country_id TEXT NOT NULL DEFAULT '',
			country_name_en TEXT NOT NULL DEFAULT '',
			country_name_ru TEXT NOT NULL DEFAULT '',
			admin1_code TEXT NOT NULL DEFAULT '',
			admin1_id TEXT NOT NULL DEFAULT '',
			admin1_name_en TEXT NOT NULL DEFAULT '',
			admin1_name_ru TEXT NOT NULL DEFAULT '',
			admin2_code TEXT NOT NULL DEFAULT '',
			admin2_id TEXT NOT NULL DEFAULT '',
			admin2_name_en TEXT NOT NULL DEFAULT '',
			admin2_name_ru TEXT NOT NULL DEFAULT '',
			latitude REAL NOT NULL,
			longitude REAL NOT NULL,
			timezone TEXT NOT NULL,
			population INTEGER NOT NULL DEFAULT 0,
			feature_class TEXT NOT NULL DEFAULT '',
			feature_code TEXT NOT NULL DEFAULT '',
			elevation_m INTEGER NOT NULL DEFAULT 0,
			modification_date TEXT NOT NULL DEFAULT ''
		);

		CREATE TABLE city_search (
			city_id TEXT PRIMARY KEY,
			search_text TEXT NOT NULL
		);

		CREATE TABLE city_aliases (
			alias_id INTEGER PRIMARY KEY,
			city_id TEXT NOT NULL,
			language_code TEXT NOT NULL DEFAULT '',
			alias TEXT NOT NULL,
			is_preferred INTEGER NOT NULL DEFAULT 0,
			is_short INTEGER NOT NULL DEFAULT 0,
			is_colloquial INTEGER NOT NULL DEFAULT 0,
			is_historic INTEGER NOT NULL DEFAULT 0,
			valid_from TEXT NOT NULL DEFAULT '',
			valid_to TEXT NOT NULL DEFAULT ''
		);

		PRAGMA user_version = 1;
	`)
	if err != nil {
		_ = sqlDB.Close()
		t.Fatalf("create test schema: %v", err)
	}

	_, err = sqlDB.Exec(`
		INSERT INTO cities (
			id, name, name_ascii, name_en, name_ru,
			country_code, country_id, country_name_en, country_name_ru,
			admin1_code, admin1_id, admin1_name_en, admin1_name_ru,
			admin2_code, admin2_id, admin2_name_en, admin2_name_ru,
			latitude, longitude, timezone, population, feature_class,
			feature_code, elevation_m, modification_date
		) VALUES (
			'3193044', 'Podgorica', 'Podgorica', 'Podgorica', 'Подгорица',
			'ME', '3194884', 'Montenegro', 'Черногория',
			'16', '3189075', 'Podgorica', 'Подгорица',
			'', '', '', '',
			42.4304, 19.2594, 'Europe/Podgorica', 150977, 'P', 'PPLC', 48, '2025-01-01'
		);

		INSERT INTO city_search(city_id, search_text) VALUES (
			'3193044', char(31) || 'podgorica' || char(31) || 'montenegro' || char(31) || 'подгорица' || char(31) || 'titograd' || char(31)
		);

		INSERT INTO city_aliases (
			city_id, language_code, alias, is_preferred, is_short,
			is_colloquial, is_historic, valid_from, valid_to
		) VALUES ('3193044', 'sr', 'Titograd', 1, 0, 0, 0, '', '');
	`)
	if err != nil {
		_ = sqlDB.Close()
		t.Fatalf("insert test city: %v", err)
	}

	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close temporary SQLite database: %v", err)
	}

	cityDB, err := OpenEmbedded(os.DirFS(dir), "cities.db")
	if err != nil {
		t.Fatalf("open embedded city database: %v", err)
	}
	t.Cleanup(func() {
		if err := cityDB.Close(); err != nil {
			t.Errorf("close embedded city database: %v", err)
		}
	})

	return cityDB
}

func TestCloseDuringFind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		db := openTestCityDB(t)
		db.db.SetMaxOpenConns(1)
		conn, err := db.db.Conn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			if _, err := db.Find("Titograd"); err != nil {
				t.Error(err)
			}
		}()
		synctest.Wait()
		go func() {
			if err := conn.Close(); err != nil {
				t.Error(err)
			}
		}()
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := db.FindByID("3193044"); err == nil {
			t.Fatal("lookup succeeded after Close")
		}
	})
}

func TestEmbeddedSQLiteCitySearch(t *testing.T) {
	cityDB := openTestCityDB(t)
	for _, query := range []string{"Podgorica", "podg", "gori", "Подгорица", "Montenegro Podgorica"} {
		results, err := cityDB.Search(query, 10)
		if err != nil {
			t.Fatalf("Search(%q): %v", query, err)
		}
		if len(results) != 1 {
			t.Errorf("Search(%q): got %d results, want 1", query, len(results))
			continue
		}
		if results[0].ID != "3193044" {
			t.Errorf("Search(%q): got city ID %s, want 3193044", query, results[0].ID)
		}
	}

	city, err := cityDB.FindByID("3193044")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if city.Name != "Podgorica" {
		t.Errorf("Name = %q, want Podgorica", city.Name)
	}
	if city.DisplayName("ru") != "Подгорица" {
		t.Errorf("Russian display name = %q, want Подгорица", city.DisplayName("ru"))
	}
	if city.DisplayName("sr") != "Titograd" {
		t.Errorf("Serbian display name = %q, want Titograd", city.DisplayName("sr"))
	}

	found, err := cityDB.Find("Titograd")
	if err != nil {
		t.Fatalf("Find alias: %v", err)
	}
	if found.ID != "3193044" {
		t.Errorf("Find alias returned city ID %s, want 3193044", found.ID)
	}
}

func TestNormalizeQuery(t *testing.T) {
	got := normalizeQuery("  New, York (USA) — test;  ")
	want := "new york usa test"
	if got != want {
		t.Fatalf("normalizeQuery() = %q, want %q", got, want)
	}
}
