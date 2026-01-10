package dal

import (
	"context"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"shortener/common"
	"strconv"
)

type PgCreateShortenLinkRepository struct {
	db *gorm.DB
}

var pgCreateShortenLinkRepository = PgCreateShortenLinkRepository{
	CreateDataBase(),
}

func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&ShortenLinkEntity{},
		&ClickEntity{},
	)
	if err != nil {
		panic(err)
	}
}

func CreateDataBase() *gorm.DB {
	user := common.GetMastEnv("DN_POSTGRES_USER")
	password := common.GetMastEnv("DN_POSTGRES_PASSWORD")

	dsn := "host=postgres" +
		" port=" + strconv.Itoa(5432) +
		" user=" + user +
		" dbname=postgres" +
		" password=" + password

	log.Println(dsn)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic(err)
	}

	Migrate(db)
	return db
}

func GetPgRepository() Repository {
	return &pgCreateShortenLinkRepository
}

func (r *PgCreateShortenLinkRepository) Create(shortenLink *ShortenLinkEntity) error {
	ctx := context.Background()

	err := gorm.G[ShortenLinkEntity](r.db).
		Create(ctx, shortenLink)

	if err != nil {
		log.Fatal(err)
		return err
	}

	return nil
}

func (r *PgCreateShortenLinkRepository) Update(shortenLink *ShortenLinkEntity) error {

	r.db.Model(&shortenLink).Updates(ShortenLinkEntity{
		ShortenLink:  shortenLink.ShortenLink,
		OriginalLink: shortenLink.OriginalLink,
		Clicks:       shortenLink.Clicks,
	})

	return nil
}

func (r *PgCreateShortenLinkRepository) GetByShortenLink(shortenLink string) (*ShortenLinkEntity, error) {
	ctx := context.Background()

	link, err := gorm.G[ShortenLinkEntity](r.db).
		Preload("Clicks", func(tx gorm.PreloadBuilder) error {
			return nil
		}).
		Where("shorten_link = ?", shortenLink).
		First(ctx)

	if err != nil {
		log.Println(err)
		return nil, err
	}

	return &link, nil
}
