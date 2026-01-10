package commands

import (
	"shortener/dal"
	"time"
)

type GetAnalyticsShortenQuery struct {
	ShortLink string
}

type GetAnalyticsShortenQueryResult struct {
	Clicks []Click
}

type Click struct {
	UserAgent string
	IpAddress string
	Timestamp time.Time
}

type GetAnalyticsShortenQueriesHandler struct {
	repository dal.Repository
}

func NewGetAnalyticsShortenQueriesHandler() *GetAnalyticsShortenQueriesHandler {
	return &GetAnalyticsShortenQueriesHandler{
		repository: dal.GetRepository(),
	}
}

func (handler *GetAnalyticsShortenQueriesHandler) GetAnalyticsShorten(query GetAnalyticsShortenQuery) (*GetAnalyticsShortenQueryResult, error) {
	link, err := handler.repository.GetByShortenLink(query.ShortLink)
	if err != nil {
		return nil, err
	}

	clicks := make([]Click, 0)

	for _, click := range link.Clicks {
		clicks = append(clicks, Click{
			UserAgent: click.UserAgent,
			IpAddress: click.IpAddress,
			Timestamp: click.Timestamp,
		})
	}

	result := &GetAnalyticsShortenQueryResult{
		Clicks: clicks,
	}

	return result, nil
}
