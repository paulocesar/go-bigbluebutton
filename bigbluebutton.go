package bigbluebutton

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/xml"
	"io/ioutil"
	"net/http"
	"strings"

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

	url := s.Url + "api/" + method + "?"

	if params != "" {
		url += params + "&"
	}

	url += "checksum=" + hex.EncodeToString(bs.Sum(nil))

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

func GetResponseXml(res *http.Response) (string, error) {
	bs, err := ioutil.ReadAll(res.Body)

	if err != nil {
		return "", err
	}

	return string(bs), nil
}

func Unmarshal(httpRes *http.Response, res interface{}) error {
	bs, err := ioutil.ReadAll(httpRes.Body)

	if err != nil {
		return err
	}

	if err := xml.Unmarshal(bs, res); err != nil {
		return err
	}

	return nil
}
