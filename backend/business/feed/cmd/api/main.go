package main

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"log"
	"net/http"
	"os"
	"seven/feed/internal/controllers"
	"seven/feed/internal/infra/clients"
	"seven/feed/internal/infra/repositories"
	"seven/feed/internal/usecases"
	"time"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	store := repositories.Store{DB: db}
	files, err := clients.Open(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	rewards := clients.Habits{URL: os.Getenv("HABITS_URL"), Client: &http.Client{Timeout: 6 * time.Second}}
	api := controllers.API{
		Interact:    usecases.Interact{Store: store},
		Thread:      usecases.Thread{Store: store},
		Invite:      usecases.Invite{Store: store},
		Preferences: usecases.Preferences{Store: store},
		Read:        usecases.Read{Store: store},
		Inbox:       usecases.Inbox{Store: store},
		Flag:        usecases.Flag{Store: store},
		Queue:       usecases.Queue{Store: store},
		Review:      usecases.Review{Store: store},
		Evidence:    usecases.Evidence{Store: store, Files: files},
		Sessions:    store, List: usecases.List{Store: store}, Events: usecases.Events{Source: rewards},
		Create: usecases.Create{Store: store, Files: files, Rewards: rewards}, Photo: usecases.Photo{Store: store, Files: files},
		Edit: usecases.Edit{Store: store}, Remove: usecases.Remove{Store: store}, Report: usecases.Report{Store: store}}
	go func() {
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			if err := store.Cleanup(ctx, files.Delete); err != nil {
				log.Print("feed cleanup will retry")
			}
			cancel()
			time.Sleep(time.Minute)
		}
	}()
	server := http.Server{Addr: ":8080", Handler: api, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second}
	log.Fatal(server.ListenAndServe())
}
