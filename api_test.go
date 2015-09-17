package bigbluebutton

import (
	"testing"
)

var url = "http://104.131.160.203/bigbluebutton/"
var secret = "5d147f71304097fab535120c809545bc"
var server = NewServer(url, secret)

func TestGetMeetings(t *testing.T) {
	res, err := server.GetMeetings()

	if err != nil {
		t.Error(err)
		return
	}

	if res.ReturnCode != "SUCCESS" {
		t.Errorf("%s should be equal %s", res.ReturnCode, "SUCCESS")
	}
}
