package zero

import (
	"net/http"
	"time"
)

type Zero interface {
	Input(string) (N, error)
	Output(...N) []N
	Post(string, func()) error
	Posts() []N
	Frame(string) (*One, error)
	Frames(...*One) N
}

type zero struct {
	client *http.Client
	public []N
	posts  []N
	frames N
}

func NewZero() Zero {
	return &zero{
		client: &http.Client{Timeout: 10 * time.Second},
		public: make([]N, 0),
		posts:  make([]N, 0),
		frames: make(N, 0),
	}
}

func (z *zero) Output(inputs ...N) []N {
	z.public = append(z.public, inputs...)
	return z.public
}
