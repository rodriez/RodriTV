package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/suite"
)

type RoutesTestSuite struct {
	suite.Suite
}

func TestRoutes(t *testing.T) {
	suite.Run(t, new(RoutesTestSuite))
}

func (s *RoutesTestSuite) post(headers map[string]string) (*httptest.ResponseRecorder, bool) {
	served := false
	handler := sameOriginOnly(func(http.ResponseWriter, *http.Request) { served = true })
	req := httptest.NewRequest(http.MethodPost, "http://192.168.0.10:9291/channels/reload", nil)
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	return rec, served
}

func (s *RoutesTestSuite) TestSameOriginOnlyWithAnotherOrigin() {
	rec, served := s.post(map[string]string{"Origin": "http://other.example.com", "Sec-Fetch-Site": "cross-site"})

	s.Equal(http.StatusForbidden, rec.Code)
	s.False(served)
}

func (s *RoutesTestSuite) TestSameOriginOnlyWithoutBrowser() {
	rec, served := s.post(nil)

	s.Equal(http.StatusOK, rec.Code)
	s.True(served)
}
