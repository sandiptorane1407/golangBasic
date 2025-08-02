package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/spf13/cast"
)

type Date time.Time // time format should be YYYY-MM-DD

type Schedule struct {
	From Date `json:"from,omitempty"`
}

func (d *Date) UnmarshalJSON(b []byte) (err error) {
	t := strings.Trim(string(b), "\"")
	fmt.Println(t)
	if t == "null" || t == "" {
		*d = Date(time.Time{})
		return nil
	}

	parsedTime, err := time.Parse("2006-01-02", t)
	*d = Date(parsedTime)
	return err
}

func (d *Date) MarshalJSON() ([]byte, error) {
	fmt.Println("marshall func", d)
	if d.ToTime().IsZero() {
		return []byte(nil), nil
	}

	return []byte(d.ToTime().Format("2006-01-02")), nil
}

func (d *Date) ToTime() time.Time {
	return time.Time(*d)
}

func main() {

	t, err := time.Parse(time.RFC3339, "2023-01-31T07:00:02+05:30")
	if err != nil {
		log.Println("parsing error", err)
	}

	fmt.Println("t:", t.UTC().Format(time.RFC3339))
	fmt.Println("t date end time:", t.Truncate(24*time.Hour))
	fmt.Println("current time:", time.Now().Format(time.RFC3339))
	fmt.Println("current time:", time.Now().UTC())

	fmt.Println("time using cast:", cast.ToTime("2022-08-02T00:00:00Z").AddDate(0, 0, 60).Format("2006-01-02"))
	duration := t.Hour()*60*60 + t.Minute()*60 + t.Second()
	fmt.Println("end time of date:", t.Add(-time.Duration(duration)*time.Second).UTC().Add(24*time.Hour))
}
