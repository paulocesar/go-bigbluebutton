package bigbluebutton

import (
	"fmt"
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

	fmt.Print(res)
}
