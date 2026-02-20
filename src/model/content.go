package model

import (
	"fmt"
	"time"

	"github.com/Pkra99/go-web-crawler/src/pkg/crypto"
)

type Content struct {
	Id        string    `json: "id, omitempty"`
	Domain    string    `json: "domain"`
	URL       string    `json: "url"`
	Title     string    `json: "title"`
	Desc      string    `json: "desc"`
	RawHTML   string    `json: "rawhtml"`
	Content   string    `json: "content`
	Text      string    `json: "text"`
	CreatedAt time.Time `json: "created_at"`
	UpdatedAt time.Time `json: "updated_at"`
}

func(c *Content) Insert() error {
	c.Id = crypto.Md5(c.URL)
	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()

	_,err := content.InsertOne(ctx, c)
	if err != nil {
		return fmt.Errorf("Failed to insert doc%+v, err: %s", c, err)
	}
	return nil
}