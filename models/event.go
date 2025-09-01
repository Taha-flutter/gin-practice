package Models

import (
	"errors"
	"gin_practice/db"
	"time"
)

type Event struct {
	Id          int
	Name        string
	Description string
	Location    string
	Date        time.Time
	UserId      int
}

var events = []Event{}

func (event *Event) SaveEvent() error {
	query := `INSERT INTO events(name, description, location, dateTtime, user_id)
	VALUES (?, ?, ?, ?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	stmt.Exec(event.Name, event.Description, event.Location, event.Date, event.UserId)
	if event.Id == 0 {
		return errors.New("id cannot be 0")
	}
	events = append(events, *event)
	return nil
}

func GetAllEvent() []Event {
	return events

}
