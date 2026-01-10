package commands

import (
	"shortener/common"
	"shortener/dal"
	"strconv"
)

const prefix = "https://localhost:8080/s/"

type CreateShortenLinkCommand struct {
	Link string
}

type CreateShortenLinkHandler struct {
	repository dal.Repository
}

func NewCreateShortenLinkCommandHandler() *CreateShortenLinkHandler {
	return &CreateShortenLinkHandler{
		repository: dal.GetRepository(),
	}
}

func (handler *CreateShortenLinkHandler) CreateShortenLink(command CreateShortenLinkCommand) (string, error) {
	err := common.ValidateUrl(command.Link)
	if err != nil {
		return "", err
	}

	entity := dal.ShortenLinkEntity{
		OriginalLink: command.Link,
		ShortenLink:  "",
	}

	err = handler.repository.Create(&entity)

	shortenLink := common.EncodeBase62(entity.Id)
	entity.ShortenLink = shortenLink
	err = handler.repository.Update(&entity)
	if err != nil {
		return "", err
	}

	return strconv.Itoa(entity.Id), nil
}
