package bigbluebutton

func (s *Server) GetMeetings() (*[]string, error) {
	res, err := s.Request("getMeetings", nil, nil)

	if err != nil {
		return nil, err
	}

	r := Response{}
	if err := Unmarshal(res, &r); err != nil {
		return nil, err
	}

	temp := []string{"TODO"}
	return &temp, nil
}
