package supabase

import (
	"log"
	"os"

	supa "github.com/supabase-community/supabase-go"
)

var Client *supa.Client

func Init() {
	url := os.Getenv("SUPABASE_URL")
	key := os.Getenv("SUPABASE_ANON_KEY")

	if url == "" || key == "" {
		log.Fatal("SUPABASE_URL / SUPABASE_ANON_KEY not set")
	}

	var err error
	Client, err = supa.NewClient(url, key, &supa.ClientOptions{})
	if err != nil {
		log.Fatal("failed init supabase client:", err)
	}

	log.Println("Supabase client initialized")
}
