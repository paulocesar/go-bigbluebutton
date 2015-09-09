package bigbluebutton

import (
	"crypto/sha1"
	//"encoding/base64"
	"encoding/hex"
	"github.com/google/go-querystring/query"
)

type Server struct {
	url    string
	secret string
}

func (s Server) GetLink(method string, data interface{}) (string, error) {
	v, err := query.Values(data)

	if err != nil {
		return "", err
	}

	params := v.Encode()
	bs := sha1.New()
	bs.Write([]byte(params))

	return params + "&checksum=" + hex.EncodeToString(bs.Sum(nil)), nil
	//return params + "&checksum=" + base64.URLEncoding.EncodeToString(bs.Sum(nil)), nil
}
