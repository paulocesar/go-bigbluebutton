package bigbluebutton

import (
	"testing"
)

var url = "http://104.131.160.203/bigbluebutton/"
var secret = "5d147f71304097fab535120c809545bc"

func CheckStr(t *testing.T, value string, expected string) {
	if value != expected {
		t.Errorf("%s should be equal %s", value, expected)
	}
}

func TestNewServer(t *testing.T) {
	var testUrl = "http://example.com"
	var testSecret = "123"

	s := NewServer(testUrl, testSecret)
	CheckStr(t, s.Url, "http://example.com/")
}

func TestGetLink(t *testing.T) {
	s := NewServer(url, secret)

	data := struct {
		MeetingId   string `url:"meetingID"`
		ModeratorPw string `url:"moderatorPW"`
		AttendeePw  string `url:"attendeePW"`
	}{"Software Development", "mod123", "att123"}

	l, err := s.GetLink("create", &data)

	if err != nil {
		t.Error(err)
		return
	}

	expected := "http://104.131.160.203/bigbluebutton/api/create" +
		"?attendeePW=att123&meetingID=Software+Development" +
		"&moderatorPW=mod123" +
		"&checksum=6c6c2369941b22ed746e36ac61cd5f8f947dd308"

	CheckStr(t, l, expected)
}

func TestRequest(t *testing.T) {
	s := NewServer(url, secret)

	data := struct {
		MeetingId   string `url:"meetingID"`
		ModeratorPw string `url:"moderatorPW"`
		AttendeePw  string `url:"attendeePW"`
	}{"Software Development", "mod123", "att123"}

	res, err := s.Request("create", &data, nil)
	if err != nil {
		t.Error(err)
		return
	}

	bbbRes := &Response{}

	if err = bbbRes.Unmarshal(res); err != nil {
		t.Error(err)
		return
	}

	CheckStr(t, bbbRes.ReturnCode, "SUCCESS")
}
