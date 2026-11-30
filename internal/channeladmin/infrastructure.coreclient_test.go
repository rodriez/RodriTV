package channeladmin_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodriez/RodriTV/internal/channeladmin"
	"github.com/stretchr/testify/suite"
)

type CoreClientTestSuite struct {
	suite.Suite
}

func TestCoreClient(t *testing.T) {
	suite.Run(t, new(CoreClientTestSuite))
}

func (s *CoreClientTestSuite) reload(status int, body string) error {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.Equal(http.MethodPost, r.Method)
		s.Equal("/channels/reload", r.URL.Path)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	client := channeladmin.NewCoreClient(server.URL+"/", server.Client())

	return client.Reload(context.Background())
}

func (s *CoreClientTestSuite) TestReloadSuccessfully() {
	err := s.reload(http.StatusOK, `{"updated":true}`)

	s.NoError(err)
}

func (s *CoreClientTestSuite) TestReloadWithListNotUpdated() {
	err := s.reload(http.StatusOK, `{"updated":false}`)

	s.ErrorIs(err, channeladmin.ErrListNotReloaded)
}

func (s *CoreClientTestSuite) TestReloadWithUnexpectedStatus() {
	err := s.reload(http.StatusInternalServerError, `{"updated":true}`)

	s.ErrorIs(err, channeladmin.ErrCoreUnavailable)
}

func (s *CoreClientTestSuite) TestReloadWithUnusableResponse() {
	err := s.reload(http.StatusOK, `{}`)

	s.ErrorIs(err, channeladmin.ErrCoreUnavailable)
}

func (s *CoreClientTestSuite) TestReloadWithUnreachableCore() {
	client := channeladmin.NewCoreClient("http://127.0.0.1:1", http.DefaultClient)

	err := client.Reload(context.Background())

	s.ErrorIs(err, channeladmin.ErrCoreUnavailable)
}
