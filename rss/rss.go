package rss

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
	"time"
)

func FetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	var (
		rssFeed RSSFeed
		client  = &http.Client{
			Timeout: 30 * time.Second,
		}
	)

	// Create new request
	request, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return &rssFeed, err
	}

	// Add header for user agent to the request
	request.Header.Add("User-Agent", "gator")

	// Execute the API request
	response, err := client.Do(request)
	if err != nil {
		return &rssFeed, err
	}

	// Read all response into bytes
	bts, err := io.ReadAll(response.Body)
	if err != nil {
		return &rssFeed, err
	}

	if err := xml.Unmarshal(bts, &rssFeed); err != nil {
		return &rssFeed, err
	}

	for position, rss := range rssFeed.Channel.Items {
		rssFeed.Channel.Items[position].Title = html.UnescapeString(rss.Title)
		rssFeed.Channel.Items[position].Description = html.UnescapeString(rss.Description)
	}

	return &rssFeed, err
}
