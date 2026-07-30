package domain

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

const MaxLenURL = 50

var ErrInvalidURL = errors.New("неверный формат url")

type Url struct {
	Url string `json:"url"`
}

func (u Url) Validation() error {
	if u.Url == "" {
		return fmt.Errorf("%v: значение пустое", ErrInvalidURL)
	}
	if utf8.RuneCountInString(u.Url) > MaxLenURL {
		return fmt.Errorf("%v: значение больше %v символов", ErrInvalidURL, MaxLenURL)
	}
	parsed, err := url.Parse(u.Url)
	if err != nil {
		return fmt.Errorf("%v: %v", ErrInvalidURL, err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("%v: значение не имеет протокола", ErrInvalidURL)
	}
	return nil
}
