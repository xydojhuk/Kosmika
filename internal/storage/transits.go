package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"

	"github.com/xydojhuk/Kosmika/astro/transits"
)

const (
	algorithmVersion = "transits-v2"
	maxProfilesSize  = 1 << 20
	maxCalendarSize  = 16 << 20
)

func parameters(p transits.Profile) transits.Profile {
	p.Name, p.City = "", ""
	if len(p.Time) == 5 {
		p.Time += ":00"
	}
	return p
}

func calendarKey(r transits.Request) ([]byte, error) {
	r.Profile = parameters(r.Profile)
	if len(r.Orbs) == 0 {
		r.Orbs = nil
	}
	key, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(append([]byte(algorithmVersion+"\n"), key...))
	return sum[:], nil
}

func (s *Store) Profiles() ([]transits.Profile, error) {
	if s.profileErr != nil {
		return nil, s.profileErr
	}
	rows, err := s.db.Query("SELECT id,payload FROM profiles ORDER BY rowid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	profiles := []transits.Profile{}
	for rows.Next() {
		var id string
		var data []byte
		var p transits.Profile
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		if json.Unmarshal(data, &p) != nil || p.ID != id || transits.ValidateProfile(p) != nil {
			return nil, errCorrupt
		}
		profiles = append(profiles, p)
	}
	return profiles, rows.Err()
}

const insertProfile = "INSERT INTO profiles(id,parameters,payload) VALUES(?,?,?)"

func profileData(p transits.Profile) ([]byte, []byte, error) {
	if err := transits.ValidateProfile(p); err != nil {
		return nil, nil, err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return nil, nil, err
	}
	if len(data) > maxProfilesSize {
		return nil, nil, errTooLarge
	}
	params, err := json.Marshal(parameters(p))
	return params, data, err
}

func (s *Store) Save(p transits.Profile) error {
	if s.profileErr != nil {
		return s.profileErr
	}
	params, data, err := profileData(p)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(insertProfile+" ON CONFLICT(id) DO UPDATE SET parameters=excluded.parameters,payload=excluded.payload", p.ID, params, data)
	return err
}

func (s *Store) Delete(id string) error {
	if s.profileErr != nil {
		return s.profileErr
	}
	_, err := s.db.Exec("DELETE FROM profiles WHERE id=?", id)
	return err
}

func calendarDigest(key, data []byte) []byte {
	h := sha256.New()
	h.Write(key)
	h.Write(data)
	return h.Sum(nil)
}

func (s *Store) Load(r transits.Request) (*transits.Calendar, bool) {
	key, err := calendarKey(r)
	if err != nil || s.profileErr != nil {
		return nil, false
	}
	var data, digest []byte
	err = s.db.QueryRow("SELECT payload,checksum FROM calendars WHERE key=? AND length(payload)<=?", key, maxCalendarSize).Scan(&data, &digest)
	var c *transits.Calendar
	if err != nil || !bytes.Equal(digest, calendarDigest(key, data)) || json.Unmarshal(data, &c) != nil || c == nil {
		return nil, false
	}
	return c, true
}

func (s *Store) Put(r transits.Request, c *transits.Calendar) error {
	if s.profileErr != nil {
		return s.profileErr
	}
	if c == nil {
		return errors.New("storage: nil calendar")
	}
	key, err := calendarKey(r)
	if err != nil {
		return err
	}
	params, err := json.Marshal(parameters(r.Profile))
	if err != nil {
		return err
	}
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if len(data) > maxCalendarSize {
		return errTooLarge
	}
	_, err = s.db.Exec(`INSERT OR REPLACE INTO calendars(key,profile_id,checksum,payload)
 SELECT ?,id,?,? FROM profiles WHERE id=? AND parameters=?`, key, calendarDigest(key, data), data, r.Profile.ID, params)
	return err
}
