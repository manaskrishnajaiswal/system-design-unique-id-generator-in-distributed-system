package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"system-design-unique-id-generator-in-distributed-system/snowflake"
)

func main() {
	dc := envInt("DATACENTER_ID", 1)
	worker := envInt("MACHINE_ID", 0)
	port := env("PORT", "8080")

	gen, err := snowflake.NewGenerator(dc, worker)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	http.HandleFunc("/next-id", func(w http.ResponseWriter, r *http.Request) {
		id, _ := gen.NextID()
		_ = json.NewEncoder(w).Encode(map[string]string{
			"id": strconv.FormatInt(id, 10),
		})
	})

	log.Printf("Snowflake service running on :%s (dc=%d worker=%d)", port, dc, worker)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		i, _ := strconv.ParseInt(v, 10, 64)
		return i
	}
	return def
}
