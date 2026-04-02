package watcher

import (
	"log"
	"time"
)

func StartAuctionMonitor(sendCommand func(id string)) {
	go func() {
		for {
			time.Sleep(1 * time.Minute)

			now := time.Now().UTC()
			for id, auction := range Auctions {
				if auction.Status != "open" || auction.HighestBidder == "" {
					continue
				}
				if now.Sub(auction.LastBidTime) > 5*time.Minute {
					log.Printf("Auction %s is inactive >1h. Sending close command\n", id)
					sendCommand(id)
					Auctions[id] = auction
				}
			}
		}
	}()
}
