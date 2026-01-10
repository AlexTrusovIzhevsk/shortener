package dal

type Repository interface {
	Create(shortenLink *ShortenLinkEntity) error
	Update(shortenLink *ShortenLinkEntity) error
	GetByShortenLink(shortenLink string) (*ShortenLinkEntity, error)
}

func GetRepository() Repository {
	return GetPgRepository()
}
