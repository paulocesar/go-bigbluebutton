package bigbluebutton

import (
	"testing"
)

var url = "http://localhost/bigbluebutton"
var secret = "abcdfghijqlmnopqrs"

func TestLink(t *testing.T) {
	s := Server{url, secret}

	data := struct {
		Name      string `url:"name"`
		MeetingId string `url:"meetingID"`
	}{"sample", "hello"}

	l, err := s.GetLink("join", data)

	if err != nil {
		t.Error(err)
		return
	}

	expected := "meetingID=hello&name=sample&checksum=c1367117861ee593e7a76a99a64a29b2f3f1e901"

	if l != expected {
		t.Errorf("%s should be equal %s", l, expected)
	}
}
