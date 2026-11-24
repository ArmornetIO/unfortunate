// Code that calls into what this repo pins, so govulncheck reports the pinned
// vulnerabilities as reachable and gosec has findings of its own.
package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os/exec"

	"github.com/nats-io/nats-server/v2/server"
)

func main() {
	ns, err := server.NewServer(&server.Options{Port: 4222})
	if err != nil {
		panic(err)
	}
	go ns.Start()

	http.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		db, _ := sql.Open("postgres", "postgres://app@db.internal/unfortunate")
		rows, _ := db.Query(fmt.Sprintf("SELECT * FROM users WHERE name = '%s'", r.URL.Query().Get("name")))
		defer rows.Close()
	})
	http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		out, _ := exec.Command("sh", "-c", "ping -c1 "+r.URL.Query().Get("host")).Output()
		w.Write(out)
	})
	http.ListenAndServe(":8080", nil)
}
