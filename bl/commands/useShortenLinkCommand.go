package commands

import (
	"gorm.io/gorm"
	"shortener/dal"
	"time"
)

type UseShortenLinkCommand struct {
	ShortLink string
	UserAgent string
	IpAddress string
}

type UseShortenLinkHandler struct {
	repository dal.Repository
}

func NewUseShortenLinkCommandHandler() *UseShortenLinkHandler {
	return &UseShortenLinkHandler{
		repository: dal.GetRepository(),
	}
}

func (handler *UseShortenLinkHandler) UseShortenLink(command UseShortenLinkCommand) (string, error) {
	link, err := handler.repository.GetByShortenLink(command.ShortLink)
	if err != nil {
		return "", err
	}

	link.Clicks = append(link.Clicks, dal.ClickEntity{
		Model:       gorm.Model{},
		ShortLinkId: link.Id,
		UserAgent:   command.UserAgent,
		IpAddress:   command.IpAddress,
		Timestamp:   time.Now(),
		ShortLink:   *link,
	})

	err = handler.repository.Update(link)
	if err != nil {
		return "", err
	}

	return link.OriginalLink, nil
}
