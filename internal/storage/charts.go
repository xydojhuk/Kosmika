package storage

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/xydojhuk/Kosmika/astro/api"
)

type ChartSummary struct {
	ID      string           `json:"id"`
	Name    string           `json:"name"`
	SavedAt string           `json:"savedAt"`
	Request api.ChartRequest `json:"request"`
}

func parseChart(payload []byte) (ChartSummary, error) {
	var chart struct {
		ChartSummary
		Data struct {
			Meta    *struct{}  `json:"meta"`
			Angles  *struct{}  `json:"angles"`
			Houses  []float64  `json:"houses"`
			Bodies  []struct{} `json:"bodies"`
			Aspects []struct{} `json:"aspects"`
		} `json:"data"`
	}
	if json.Unmarshal(payload, &chart) != nil || strings.TrimSpace(chart.ID) == "" ||
		chart.Request.Date == "" || chart.Request.Time == "" || chart.Request.CityID == "" && chart.Request.City == "" ||
		chart.Data.Meta == nil || chart.Data.Angles == nil || len(chart.Data.Houses) != 12 || len(chart.Data.Bodies) == 0 || chart.Data.Aspects == nil {
		return ChartSummary{}, errCorrupt
	}
	if _, err := time.Parse(time.RFC3339Nano, chart.SavedAt); err != nil {
		return ChartSummary{}, errCorrupt
	}
	return chart.ChartSummary, nil
}

func saveChart(tx *sql.Tx, payload []byte, update bool) error {
	chart, err := parseChart(payload)
	if err != nil {
		return err
	}
	request, err := json.Marshal(chart.Request)
	if err != nil {
		return err
	}
	if update {
		return changed(tx.Exec("UPDATE charts SET payload=? WHERE id=? AND saved_at=? AND request=?", string(payload), chart.ID, chart.SavedAt, string(request)))
	}
	_, err = tx.Exec("INSERT INTO charts(id,name,saved_at,request,payload) VALUES(?,?,?,?,?)", chart.ID, chart.Name, chart.SavedAt, string(request), string(payload))
	return err
}

func (s *Store) SaveChart(payload string, update bool) error {
	return s.write(func(tx *sql.Tx) error { return saveChart(tx, []byte(payload), update) })
}

func (s *Store) importCharts(legacy string) error {
	var records []json.RawMessage
	if json.Unmarshal([]byte(legacy), &records) != nil || records == nil {
		return errCorrupt
	}
	return s.write(func(tx *sql.Tx) error {
		for i := len(records) - 1; i >= 0; i-- {
			raw := records[i]
			fresh, err := markImport(tx, "chart", raw)
			if err != nil {
				return err
			}
			if fresh {
				if err := saveChart(tx, raw, false); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *Store) Charts(legacy string) ([]ChartSummary, error) {
	if legacy != "" {
		if err := s.importCharts(legacy); err != nil {
			return nil, err
		}
	}
	rows, err := s.db.Query("SELECT id,name,saved_at,request FROM charts ORDER BY saved_at DESC,rowid DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	charts := []ChartSummary{}
	for rows.Next() {
		var chart ChartSummary
		var request []byte
		if err := rows.Scan(&chart.ID, &chart.Name, &chart.SavedAt, &request); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(request, &chart.Request); err != nil {
			return nil, err
		}
		charts = append(charts, chart)
	}
	return charts, rows.Err()
}

func (s *Store) Chart(id string) (string, error) {
	var payload string
	err := s.db.QueryRow("SELECT payload FROM charts WHERE id=?", id).Scan(&payload)
	return payload, err
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (s *Store) RenameChart(id, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errCorrupt
	}
	return changed(s.db.Exec("UPDATE charts SET name=? WHERE id=?", name, id))
}

func (s *Store) DeleteChart(id string) error {
	return changed(s.db.Exec("DELETE FROM charts WHERE id=?", id))
}
