package bigbluebutton

func (s *Server) GetMeetings() ([]string, error) {
	res, err := s.Request("getMeeings", nil, nil)

	if err != nil {
		return nil, err
	}

	r := Response{}
	if err := Unmarshal(res, &r); err != nil {
		return nil, err
	}

	temp := [2]string{"class 1", "class 2"}
	return &temp, nil
}
