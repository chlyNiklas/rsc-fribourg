// Package content implements a content provider, it will be used to fetch all the content of the website.
package content

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/chlyNiklas/rsc-fribourg/internal/web/weberror"
)

var ErrNotImplemented = fmt.Errorf("%w: not yet implemented", errors.ErrUnsupported)

type Service struct{}

func New() *Service {
	return &Service{}
}

type Content struct {
	HTMLMarkup io.Reader
	Images     []string // list of Images that used
	LastUpdate time.Time
}

func (s *Service) GetHighlight(ctx context.Context) (content *Content, err error) {
	return nil, ErrNotImplemented
}

func (s *Service) GetPage(ctx context.Context, page string) (content *Content, err error) {
	return nil, weberror.Status(404)
}
