package dtsender

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Sender struct {
	WebhookUrl string
	Secret     string
}

type Resp struct {
	Errcode int64  `json:"errcode"`
	Errmsg  string `json:"errmsg"`
}

type Message struct {
	Msgtype string `json:"msgtype"`
	Text    struct {
		Content string `json:"content"`
	} `json:"text,omitempty"`
	Markdown struct {
		Title string `json:"title"`
		Text  string `json:"text"`
	} `json:"markdown,omitempty"`
	At struct {
		IsAtAll   bool     `json:"isAtAll,omitempty"`
		AtMobiles []string `json:"atMobiles,omitempty"`
		AtUserIds []string `json:"atUserIds,omitempty"`
	} `json:"at,omitempty"`
}

func NewTextMessage(text string) Message {
	m := Message{
		Msgtype: "text",
	}
	m.Text.Content = text
	return m
}

func NewMarkdownMessage(title string, text string) Message {
	m := Message{
		Msgtype: "markdown",
	}
	m.Markdown.Title = title
	m.Markdown.Text = text
	return m
}

func NewSender(webhook string, secret string) Sender {
	return Sender{
		WebhookUrl: webhook,
		Secret:     secret,
	}
}

func (s *Sender) Send(m Message) error {
	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	contentType := "application/json"

	jsonobj, _ := json.Marshal(m)
	fmt.Println(string(jsonobj))

	uri := fmt.Sprintf("%s&timestamp=%s&sign=%s", s.Secret, timestamp, s.sign(timestamp, s.Secret))
	resp, err := http.Post(uri, contentType, bytes.NewBuffer(jsonobj))

	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("rspcode error")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var respbody Resp

	if err := json.Unmarshal(body, &respbody); err != nil {
		return err
	}

	if respbody.Errcode != 0 {
		return fmt.Errorf("errcode error")
	}

	return nil

}

func (s *Sender) Print(m Message) {
	jsonobj, _ := json.Marshal(m)
	fmt.Println(string(jsonobj))
}

func (s *Sender) sign(timestamp string, secret string) string {
	string_to_sign := fmt.Sprintf("%s\n%s", timestamp, secret)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(string_to_sign))
	return url.QueryEscape(base64.StdEncoding.EncodeToString(mac.Sum(nil)))
}
