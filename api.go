package bigbluebutton

func (s *Server) GetMeetings() (interface {}, err) {
	res, err := s.Request('getMeeings', nil, nil)

	if err != nil {
		return nil, err
	}
}
