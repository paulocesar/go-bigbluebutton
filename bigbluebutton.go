package bigbluebutton

import (
	"crypto/sha1"
	"encoding/hex"
	"github.com/google/go-querystring/query"
)

type Server struct {
	Url    string
	Secret string
}

func NewServer(url string, secret string) *Server {
	s := new(Server)

	if url[len(url)-1:] != "/" {
		url += "/"
	}

	s.Url = url
	s.Secret = secret
	return s
}

func (s *Server) GetLink(method string, data interface{}) (string, error) {
	v, err := query.Values(data)

	if err != nil {
		return "", err
	}

	params := v.Encode()
	bs := sha1.New()
	bs.Write([]byte(method))
	bs.Write([]byte(params))
	bs.Write([]byte(s.Secret))

	url := s.Url + "api/" + method + "?" + params + "&checksum="
	url += hex.EncodeToString(bs.Sum(nil))

	return url, nil
}

func (s *Server) Request(method string, data interface{}, body interface{}) (interface{}, error) {
	r := struct{ response string }{""}
	return &r, nil
}
