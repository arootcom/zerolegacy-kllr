package domain

import (
	"errors"
	"strings"
)

// MessageRole — автор сообщения диалога.
type MessageRole string

// Роли сообщений протокола Anthropic messages.
const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
)

// Message — одно сообщение диалога с агентом.
type Message struct {
	Role    MessageRole
	Content string
}

// ErrEmptyMessage возвращается, когда текст сообщения или ответа пуст.
var ErrEmptyMessage = errors.New("message is empty")

// ErrChatNotCreated возвращается, когда сценарию передан несозданный диалог.
var ErrChatNotCreated = errors.New("chat is not created")

// ErrEmptyReply возвращается, когда агент ответил без текста.
var ErrEmptyReply = errors.New("agent reply is empty")

// Chat — диалог с агентом. Хранит успешные обмены «вопрос — ответ»: агент не помнит
// предыдущие запросы, поэтому история целиком уходит ему с каждым новым сообщением.
type Chat struct {
	exchanges []Message
}

// NewChat создает пустой диалог.
func NewChat() *Chat {
	return &Chat{}
}

// Messages возвращает копию истории; изменить ее напрямую нельзя.
func (c *Chat) Messages() []Message {
	return append([]Message(nil), c.exchanges...)
}

// AppendTurn добавляет в конец диалога обмен: сообщение пользователя и ответ агента.
// Обмен добавляется целиком — с пустым текстом хотя бы одного из сообщений диалог
// не меняется, поэтому роли в истории всегда чередуются.
func (c *Chat) AppendTurn(question, answer string) error {
	question, answer = strings.TrimSpace(question), strings.TrimSpace(answer)
	if question == "" || answer == "" {
		return ErrEmptyMessage
	}
	c.exchanges = append(c.exchanges,
		Message{Role: RoleUser, Content: question},
		Message{Role: RoleAssistant, Content: answer},
	)
	return nil
}
