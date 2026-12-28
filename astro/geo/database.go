package geo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
	sqlitevfs "modernc.org/sqlite/vfs"
)

const cityDatabaseSchemaVersion = 1
const cityColumns = `
	id,
	name,
	name_ascii,
	name_en,
	name_ru,
	country_code,
	country_id,
	country_name_en,
	country_name_ru,
	admin1_code,
	admin1_id,
	admin1_name_en,
	admin1_name_ru,
	admin2_code,
	admin2_id,
	admin2_name_en,
	admin2_name_ru,
	latitude,
	longitude,
	timezone,
	population,
	feature_class,
	feature_code,
	elevation_m,
	modification_date
`

type DB struct {
	db       *sql.DB
	vfs      *sqlitevfs.FS
	mu       sync.RWMutex
	close    sync.Once
	closeErr error
}

type rowScanner interface {
	Scan(dest ...any) error
}

// OpenEmbedded opens a read-only SQLite database stored in an embedded filesystem.
func OpenEmbedded(files fs.FS, filename string) (*DB, error) {
	if filename == "" || strings.Contains(filename, "..") || strings.ContainsAny(filename, `/\\`) {
		return nil, fmt.Errorf("invalid embedded city database filename %q", filename)
	}

	vfsName, embeddedFS, err := sqlitevfs.New(files)
	if err != nil {
		return nil, fmt.Errorf("register embedded SQLite filesystem: %w", err)
	}

	dsn := "file:" + url.PathEscape(filename) + "?vfs=" + url.QueryEscape(vfsName) + "&mode=ro&immutable=1"
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		_ = embeddedFS.Close()
		return nil, fmt.Errorf("open city database: %w", err)
	}

	sqlDB.SetMaxOpenConns(4)
	sqlDB.SetMaxIdleConns(4)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var schemaVersion int
	if err := sqlDB.QueryRowContext(ctx, "PRAGMA user_version").Scan(&schemaVersion); err != nil {
		_ = sqlDB.Close()
		_ = embeddedFS.Close()
		return nil, fmt.Errorf("read city database schema version: %w", err)
	}

	if schemaVersion != cityDatabaseSchemaVersion {
		_ = sqlDB.Close()
		_ = embeddedFS.Close()
		return nil, fmt.Errorf(
			"unsupported city database schema version %d; expected %d",
			schemaVersion,
			cityDatabaseSchemaVersion,
		)
	}

	return &DB{
		db:  sqlDB,
		vfs: embeddedFS,
	}, nil
}

func (db *DB) Close() error {
	db.close.Do(func() {
		db.mu.Lock()
		defer db.mu.Unlock()

		var dbErr error
		if db.db != nil {
			dbErr = db.db.Close()
		}

		var vfsErr error
		if db.vfs != nil {
			vfsErr = db.vfs.Close()
		}

		db.closeErr = errors.Join(dbErr, vfsErr)
	})

	return db.closeErr
}

func scanCity(scanner rowScanner) (*City, error) {
	city := &City{}

	err := scanner.Scan(
		&city.ID,
		&city.NameOriginal,
		&city.NameASCII,
		&city.NameEnglish,
		&city.NameRussian,
		&city.CountryCode,
		&city.CountryID,
		&city.CountryEnglish,
		&city.CountryRussian,
		&city.Admin1Code,
		&city.Admin1ID,
		&city.RegionEnglish,
		&city.RegionRussian,
		&city.Admin2Code,
		&city.Admin2ID,
		&city.Admin2NameEnglish,
		&city.Admin2NameRussian,
		&city.Latitude,
		&city.Longitude,
		&city.Timezone,
		&city.Population,
		&city.FeatureClass,
		&city.FeatureCode,
		&city.ElevationM,
		&city.ModificationDate,
	)
	if err != nil {
		return nil, err
	}

	city.NameEnglish = firstNonEmpty(
		city.NameEnglish,
		city.NameASCII,
		city.NameOriginal,
	)
	city.Name = firstNonEmpty(
		city.NameEnglish,
		city.NameASCII,
		city.NameOriginal,
		city.NameRussian,
	)
	city.Region = firstNonEmpty(city.RegionEnglish, city.RegionRussian)
	city.Country = firstNonEmpty(city.CountryEnglish, city.CountryRussian)
	city.Type = strings.ToLower(city.FeatureCode)

	return city, nil
}

func (db *DB) loadAliases(city *City) error {
	rows, err := db.db.Query(`
		SELECT
			language_code,
			alias,
			is_preferred,
			is_short,
			is_colloquial,
			is_historic,
			valid_from,
			valid_to
		FROM city_aliases
		WHERE city_id = ?
		ORDER BY alias_id
	`, city.ID)
	if err != nil {
		return fmt.Errorf("load aliases for city %s: %w", city.ID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var alias CityAlias
		var preferred, short, colloquial, historic int

		if err := rows.Scan(
			&alias.LanguageCode,
			&alias.Name,
			&preferred,
			&short,
			&colloquial,
			&historic,
			&alias.ValidFrom,
			&alias.ValidTo,
		); err != nil {
			return fmt.Errorf("scan aliases for city %s: %w", city.ID, err)
		}

		alias.IsPreferred = preferred != 0
		alias.IsShort = short != 0
		alias.IsColloquial = colloquial != 0
		alias.IsHistoric = historic != 0
		city.Aliases = append(city.Aliases, alias)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate aliases for city %s: %w", city.ID, err)
	}

	return nil
}

func (db *DB) FindByID(id string) (*City, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.findByID(id)
}

func (db *DB) findByID(id string) (*City, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("city ID is empty")
	}

	city, err := scanCity(db.db.QueryRow(
		"SELECT "+cityColumns+" FROM cities WHERE id = ?",
		id,
	))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("city with ID %q not found", id)
		}
		return nil, fmt.Errorf("find city by ID %q: %w", id, err)
	}

	if err := db.loadAliases(city); err != nil {
		return nil, err
	}

	return city, nil
}

func (db *DB) Find(name string) (*City, error) {
	query := normalizeQuery(name)
	if query == "" {
		return nil, fmt.Errorf("city name is empty")
	}

	db.mu.RLock()
	defer db.mu.RUnlock()

	var id string
	err := db.db.QueryRow(`
		SELECT id
		FROM cities c
		JOIN city_search s ON s.city_id = c.id
		WHERE instr(s.search_text, char(31) || ? || char(31)) > 0
		ORDER BY c.rowid ASC
		LIMIT 1
	`, query).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("city %q not found", name)
		}
		return nil, fmt.Errorf("find city %q: %w", name, err)
	}

	return db.findByID(id)
}

func (db *DB) Search(query string, limit int) ([]City, error) {
	query = normalizeQuery(query)
	if len([]rune(query)) < 2 {
		return nil, nil
	}

	if limit <= 0 {
		limit = 15
	}
	if limit > 30 {
		limit = 30
	}

	tokens := strings.Fields(query)
	where := make([]string, 0, len(tokens))
	args := make([]any, 0, len(tokens)+3)

	for _, token := range tokens {
		where = append(where, "instr(s.search_text, ?) > 0")
		args = append(args, token)
	}

	searchSQL := `
		SELECT ` + cityColumns + `
		FROM city_search s
		CROSS JOIN cities c ON s.city_id = c.id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY
			CASE
				WHEN instr(s.search_text, char(31) || ? || char(31)) > 0 THEN 0
				WHEN instr(s.search_text, char(31) || ?) > 0 THEN 1
				ELSE 2
			END,
			CASE upper(c.feature_code)
				WHEN 'PPLC' THEN 0
				WHEN 'PPLA' THEN 1
				WHEN 'PPLA2' THEN 2
				WHEN 'PPLA3' THEN 3
				WHEN 'PPLA4' THEN 4
				WHEN 'PPL' THEN 5
				WHEN 'PPLX' THEN 6
				ELSE 4
			END,
			c.population DESC,
			COALESCE(NULLIF(c.name_en, ''), NULLIF(c.name_ascii, ''), c.name) ASC,
			COALESCE(NULLIF(c.country_name_en, ''), c.country_name_ru) ASC,
			c.rowid ASC
		LIMIT ?
	`

	args = append(args, query, query, limit)
	db.mu.RLock()
	defer db.mu.RUnlock()

	rows, err := db.db.Query(searchSQL, args...)
	if err != nil {
		return nil, fmt.Errorf("search cities for %q: %w", query, err)
	}

	result := make([]City, 0, limit)
	for rows.Next() {
		city, scanErr := scanCity(rows)
		if scanErr != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan city search result: %w", scanErr)
		}
		result = append(result, *city)
	}

	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, fmt.Errorf("iterate city search results: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close city search results: %w", err)
	}

	for i := range result {
		if err := db.loadAliases(&result[i]); err != nil {
			return nil, err
		}
	}

	return result, nil
}
