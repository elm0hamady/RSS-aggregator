package main

import (
	"database/sql"
	"log"
	"context"
	"rssagg/internal/database"
	"time"
	"sync"
	"strings"
)

func startScraping(db *database.Queries , interval time.Duration, limit int32) {
	ticker := time.NewTicker(interval)
	log.Println("Starting feed scraping with interval:", interval, "and limit:", limit)
	for ; ; <-ticker.C {
		feeds, err := db.GetNextFeedsToFetch(context.Background(), limit)
		if err != nil {
			log.Println("Error fetching feeds:", err)
			continue
		}
		waitGroup := sync.WaitGroup{}
		for _, feed := range feeds {
			waitGroup.Add(1)
			go scrapeFeed(db, &waitGroup, feed)
		}
		waitGroup.Wait()
	}
	
}

func scrapeFeed(db *database.Queries , waitGroup *sync.WaitGroup, feed database.Feed) {
		defer waitGroup.Done()
		feed , err := db.UpdateFeedLastFetched(context.Background(), feed.ID)
		if err != nil {
			log.Println("Error marking feed as fetched:", err)
			return
		}
		feedData, err := urlToFeed(feed.Url)
		if err != nil {
			log.Println("Error fetching feed data:", err)
			return
		}
		

		for _, item := range feedData.Channel.Item {
			description :=sql.NullString{}
			if item.Description != "" {
				description = sql.NullString{String: item.Description, Valid: true}
			}
			pubatetime, err := time.Parse(time.RFC1123Z, item.PubDate)
			if err != nil {
				log.Println("Error parsing publication date:", err)
				return
			}
			_, err = db.CreatePost(context.Background(), database.CreatePostParams{
				FeedID: feed.ID,
				Name: item.Title,
				Url: item.Link,
				Description: description,
				PublishedAt: pubatetime,
			})
			if err != nil {
				if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
					continue
				}
				log.Println("Error inserting feed item:", err)
				continue
			}
		}
		log.Printf("Feed %+v collected and %d items added: \n",  feedData.Channel.Title, len(feedData.Channel.Item))
		log.Println("+++++++++++++++++++++++++++++++")

	}