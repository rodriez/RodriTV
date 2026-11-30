package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/suite"
)

type SecureTestSuite struct {
	suite.Suite
	reached bool
}

func TestSecure(t *testing.T) {
	suite.Run(t, new(SecureTestSuite))
}

func (s *SecureTestSuite) SetupTest() {
	s.reached = false
}

func (s *SecureTestSuite) post(headers map[string]string) *httptest.ResponseRecorder {
	handler := secure(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { s.reached = true }),
		func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) })
	req := httptest.NewRequest(http.MethodPost, "http://192.168.0.10:9292/channels/a/pause", nil)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	return rec
}

func (s *SecureTestSuite) TestPostFromSameOriginSuccessfully() {
	s.post(map[string]string{"Origin": "http://192.168.0.10:9292"})

	s.True(s.reached)
}

func (s *SecureTestSuite) TestPostWithAnotherOrigin() {
	rec := s.post(map[string]string{"Origin": "http://example.com"})

	s.False(s.reached)
	s.Equal(http.StatusForbidden, rec.Code)
}

func (s *SecureTestSuite) TestPostWithCrossSiteFetch() {
	rec := s.post(map[string]string{"Sec-Fetch-Site": "cross-site"})

	s.False(s.reached)
	s.Equal(http.StatusForbidden, rec.Code)
}
