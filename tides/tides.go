package tides

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type MarineInstituteResponse struct {
	Table struct {
		Rows [][]any `json:"rows"`
	} `json:"table"`
}

type TideData struct {
	Time time.Time
	Tide float64
}

// GetTides fetches tide data for a given station ID and date range
func GetTides(stationID string, startTime, endTime time.Time) ([]TideData, error) {
	url := "https://erddap.marine.ie/erddap/tabledap/IMI-TidePrediction_epa.json?time,longitude,latitude,stationID,sea_surface_height&time%3E=" + startTime.Format("2006-01-02T15:04:05Z") + "&time%3C=" + endTime.Format("2006-01-02T15:04:05Z") + "&stationID=%22" + stationID + "%22"

	request, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer request.Body.Close()

	b, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, err
	}

	var response MarineInstituteResponse
	err = json.Unmarshal(b, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to parse response: %w\nResponse body: %s", err, string(b))
	}

	var data []TideData
	for _, row := range response.Table.Rows {
		var tideData TideData
		t := row[0].(string)
		tideData.Time, _ = time.Parse(time.RFC3339, t)
		tideData.Tide = row[4].(float64)
		data = append(data, tideData)
	}

	return data, nil
}

// MinMaxTide returns only the high and low tide points from the data
func MinMaxTide(data []TideData) []TideData {
	if len(data) < 2 {
		return data
	}

	var ret []TideData
	down := data[1].Tide < data[0].Tide

	for i := 1; i < len(data); i++ {
		currentValue := data[i].Tide
		previousValue := data[i-1].Tide

		if down && currentValue > previousValue {
			ret = append(ret, data[i-1])
			down = false
		} else if !down && currentValue < previousValue {
			ret = append(ret, data[i-1])
			down = true
		}
	}

	return ret
}
