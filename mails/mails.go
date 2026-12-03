// Package mails holds the application's emails.
package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

// Invite asks someone to join a board. URL is the signed accept link.
type Invite struct {
	Inviter string
	Board   string
	Role    string
	URL     string
	Days    int
}

func (m Invite) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("%s invited you to “%s”", m.Inviter, m.Board),
		View:    "mails.invite",
		Data:    m,
	}
}

// MemberJoined tells the inviter their invite was accepted.
type MemberJoined struct {
	Member  string
	Board   string
	BoardID int64
	Role    string
}

func (m MemberJoined) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("%s joined “%s”", m.Member, m.Board),
		View:    "mails.member-joined",
		Data:    m,
	}
}

// Digest sums up yesterday's changes on a user's boards.
type Digest struct {
	Name   string
	Day    string
	Boards []DigestBoard
}

type DigestBoard struct {
	ID    int64
	Name  string
	Lines []string
	More  int
}

func (m Digest) Build() mail.Message {
	subject := fmt.Sprintf("What changed on “%s”", m.Boards[0].Name)
	if len(m.Boards) > 1 {
		subject = fmt.Sprintf("What changed on %d of your boards", len(m.Boards))
	}

	return mail.Message{Subject: subject, View: "mails.digest", Data: m}
}
