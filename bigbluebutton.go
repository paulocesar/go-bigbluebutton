package bigbluebutton

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/xml"
	"github.com/google/go-querystring/query"
	"io/ioutil"
	"net/http"
	"strings"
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

func (s *Server) Request(method string, data interface{}, body interface{}) (*http.Response, error) {
	link, err := s.GetLink(method, data)
	if err != nil {
		return nil, err
	}

	if body == nil {
		return http.Get(link)
	}

	xmlString, err := xml.Marshal(body)
	if err != nil {
		return nil, err
	}

	bodyReader := strings.NewReader(xml.Header + string(xmlString))
	return http.Post(link, "application/xml", bodyReader)
}

type Response struct {
	XMLName    xml.Name `xml:"response"`
	ReturnCode string   `xml:"returncode"`
}

func (r *Response) Unmarshal(res *http.Response) error {
	bs, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if err := xml.Unmarshal(bs, r); err != nil {
		return err
	}

	return nil
}
