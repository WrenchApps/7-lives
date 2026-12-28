package main

import (
	"database/sql"
	_ "github.com/lib/pq"
	"log"
	"net/http"
	"os"
	"seven/identity/internal/controllers"
	"seven/identity/internal/infra/clients"
	"seven/identity/internal/infra/repositories"
	"seven/identity/internal/usecases/assessment"
	"seven/identity/internal/usecases/connections"
	"seven/identity/internal/usecases/federation"
	"seven/identity/internal/usecases/getprofile"
	"seven/identity/internal/usecases/logout"
	"seven/identity/internal/usecases/saveprofile"
	"seven/identity/internal/usecases/session"
	"seven/identity/internal/usecases/social"
	"time"
)

func main() {
	ttl, err := time.ParseDuration(os.Getenv("SESSION_TTL"))
	if err != nil || ttl <= 0 {
		log.Fatal("invalid SESSION_TTL")
	}
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	s := repositories.Store{DB: db}
	issuer, internal, portal := os.Getenv("OIDC_ISSUER"), os.Getenv("OIDC_INTERNAL"), os.Getenv("PORTAL_URL")
	if issuer == "" || internal == "" || portal == "" {
		log.Fatal("missing OIDC settings")
	}
	provider := clients.NewKeycloak(issuer, internal, portal)
	api := controllers.API{
		Contacts: connections.List{Store: s}, ChangeContact: connections.Change{Store: s},
		Social: social.Get{Store: s}, Visit: social.Visit{Store: s}, HideSocial: social.Hide{Store: s}, RemoveSocial: social.Remove{Store: s},
		SaveSocial:    social.Save{Store: s, Rewards: clients.Habits{Client: &http.Client{Timeout: 5 * time.Second}, URL: os.Getenv("HABITS_URL")}},
		GetAssessment: assessment.Get{Store: s}, ConfirmAssessment: assessment.Confirm{Store: s}, DismissAssessment: assessment.Dismiss{Store: s},
		Begin: federation.Begin{Flows: s, Provider: provider}, Complete: federation.Complete{Flows: s, Accounts: s, Provider: provider, TTL: ttl}, LogoutURL: provider.LogoutURL,
		Session: session.New(s), Logout: logout.New(s),
		GetProfile: getprofile.New(s), SaveProfile: saveprofile.New(s),
		Secure: os.Getenv("COOKIE_SECURE") != "false",
	}
	server := http.Server{Addr: ":8080", Handler: api, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	log.Fatal(server.ListenAndServe())
}
