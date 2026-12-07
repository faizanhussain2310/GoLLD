package main

import (
	"fmt"
	"math/rand"
)

type Comment struct {
	id   string
	body string
}

func NewComment(body string) *Comment {
	return &Comment{
		id:   generateCommentID(),
		body: body,
	}
}

func generateCommentID() string {
	return fmt.Sprintf("Comment-%d", rand.Intn(1000000))
}

