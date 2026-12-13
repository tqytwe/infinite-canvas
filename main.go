package main

import (
	"log"
	"os"
	"time"

	"github.com/tigerowo/infinite-canvas/config"
	"github.com/tigerowo/infinite-canvas/handler"
	"github.com/tigerowo/infinite-canvas/repository"
	"github.com/tigerowo/infinite-canvas/router"
	"github.com/tigerowo/infinite-canvas/service"
)

func main() {
	if err := config.Load(); err != nil {
		log.Fatal(err)
	}
	if marker := os.Getenv("ROLLOUT_ACTIVE_FILE"); marker != "" {
		if _, err := repository.DB(); err != nil {
			log.Fatal(err)
		}
		go func() {
			for {
				if b, err := os.ReadFile(marker); err == nil && string(b) == "active\n" {
					startJobs()
					log.Print("ROLLOUT_JOBS_STARTED")
					return
				}
				time.Sleep(250 * time.Millisecond)
			}
		}()
	} else {
		if err := service.EnsureDefaultAdmin(); err != nil {
			log.Fatal(err)
		}
		if err := service.EnsureDefaultAgentSkills(); err != nil {
			log.Fatal(err)
		}
		startJobs()
	}
	log.Fatal(router.New().Run(":" + config.Cfg.Port))
}

func startJobs() {
	service.StartPromptSyncScheduler()
	service.StartCanvasProjectCleanupScheduler()
	handler.StartVideoTaskPoller()
}
