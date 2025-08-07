package models

import (
	"www-web-golang/db"
)

type Gallery struct {
	ID          int
	Name        string
	Description string
	Date        string
	Image       string
}

func GetAll() ([]Gallery, error) {
	rows, err := db.Conn.Query("SELECT * FROM galleries ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var galleries []Gallery
	for rows.Next() {
		var g Gallery
		rows.Scan(&g.ID, &g.Name, &g.Description, &g.Date, &g.Image)
		galleries = append(galleries, g)
	}
	return galleries, nil
}

func GetByID(id string) (Gallery, error) {
	var g Gallery
	err := db.Conn.QueryRow("SELECT * FROM galleries WHERE id = ?", id).Scan(&g.ID, &g.Name, &g.Description, &g.Date, &g.Image)
	return g, err
}

func Create(g Gallery) error {
	_, err := db.Conn.Exec("INSERT INTO galleries (name, description, date, image) VALUES (?, ?, ?, ?)",
		g.Name, g.Description, g.Date, g.Image)
	return err
}

func Update(g Gallery) error {
	_, err := db.Conn.Exec("UPDATE galleries SET name=?, description=?, date=?, image=? WHERE id=?",
		g.Name, g.Description, g.Date, g.Image, g.ID)
	return err
}

func Delete(id string) error {
	_, err := db.Conn.Exec("DELETE FROM galleries WHERE id = ?", id)
	return err
}
