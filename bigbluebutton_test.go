package bigbluebutton

import (
	"testing"
)

var url = "http://192.168.25.183/bigbluebutton/"
var secret = "f9caeab233f2a50d74f5bbe4d4ddfa82"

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

	l, err := s.GetLink("join", data)

	if err != nil {
		t.Error(err)
		return
	}

	expected := "http://192.168.25.183/bigbluebutton/api/" +
		"join?meetingID=hello&name=sample" +
		"&checksum=96439ae007036f5927e4883d892e84366e64b582"

	CheckStr(t, l, expected)
}
