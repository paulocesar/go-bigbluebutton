package bigbluebutton

import (
	"bytes"
	"io"
	"net/http"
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

	httpRes, err := s.Request("create", &data, nil)
	if err != nil {
		t.Error(err)
		return
	}

	bbbRes := Response{}

	if err = Unmarshal(httpRes, &bbbRes); err != nil {
		t.Error(err)
		return
	}

	CheckStr(t, bbbRes.ReturnCode, "SUCCESS")
}

type TestBody struct {
	io.Reader
}

func (TestBody) Close() error { return nil }

func TestResponse(t *testing.T) {
	data := `
		<response>
			<returncode>SUCCESS</returncode>
			<meetingID>Software Development</meetingID>
			<attendeePW>att123</attendeePW>
			<moderatorPW>mod123</moderatorPW>
			<createTime>1442270935500</createTime>
			<createDate>Mon Sep 14 18:48:55 EDT 2015</createDate>
			<hasUserJoined>false</hasUserJoined>
			<duration>0</duration>
			<hasBeenForciblyEnded>false</hasBeenForciblyEnded>
			<messageKey></messageKey>
			<message></message>
		</response>
	`

	xmlRes := &http.Response{}
	xmlRes.Body = TestBody{bytes.NewBufferString(data)}

	r := struct {
		Response
		MeetingId   string `xml:"meetingID"`
		AttendeePw  string `xml:"attendeePW"`
		ModeratorPw string `xml:"moderatorPW"`
	}{}

	Unmarshal(xmlRes, &r)

	CheckStr(t, r.ReturnCode, "SUCCESS")
	CheckStr(t, r.MeetingId, "Software Development")
	CheckStr(t, r.AttendeePw, "att123")
	CheckStr(t, r.ModeratorPw, "mod123")
}
