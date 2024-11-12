//SPDX-FileCopyrightText: Copyright 2022-2024 深圳市同心圆网络有限公司
//SPDX-License-Identifier: GPL-3.0-only

package mail_serv

import (
	"fmt"
	"io"

	"github.com/emersion/go-smtp"
	"github.com/mnako/letters"
)

type MailBackEnd struct{}

func (be *MailBackEnd) NewSession(c *smtp.Conn) (smtp.Session, error) {
	return &MailSession{}, nil
}

type MailSession struct {
	from string
	to   string
}

func (s *MailSession) Reset() {
	s.from = ""
	s.to = ""
}

func (s *MailSession) Logout() error {
	return nil
}

func (s *MailSession) Mail(from string, opts *smtp.MailOptions) error {
	fmt.Println(from)
	return nil
}

func (s *MailSession) Rcpt(to string, opts *smtp.RcptOptions) error {
	fmt.Println(to)
	return nil
}

func (s *MailSession) Data(r io.Reader) error {
	email, err := letters.ParseEmail(r)
	if err != nil {
		return err
	}
	fmt.Println(email.Text, email.HTML)
	return nil
}
