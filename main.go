package main

import (
  "context"
	"log"
	"net/http"
  "os"
  "time"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

func main() {
  token := os.Getenv("HCLOUD_TOKEN")
	client := hcloud.NewClient(
		hcloud.WithToken(token),
		hcloud.WithHTTPClient(&http.Client{
			Timeout: 10 * time.Second,
		}),
	)

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := r.URL.Query()
		ipv4 := data.Get("ipv4")
		ipv6 := data.Get("ipv6")

		if ipv4 == "" || ipv6 == "" {
			http.Error(w, "Missing ipv4 or ipv6 parameter", http.StatusBadRequest)
			return
		}

		log.Printf("Updating address to %s / %s", ipv4, ipv6)

		ctx := context.Background()
		zoneName := "ocstro.net"

		// Update A record
		resp, _, err := client.Zone.SetRRSetRecords(ctx, &hcloud.ZoneRRSet{
			Zone: &hcloud.Zone{Name: zoneName},
			Name: "home",
			Type: hcloud.ZoneRRSetTypeA,
		}, hcloud.ZoneRRSetSetRecordsOpts{
			Records: []hcloud.ZoneRRSetRecord{
				{Value: ipv4},
			},
		})

		if err != nil {
			log.Printf("Failed to update A record: %+v", err.Error())
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		log.Printf("Hetzner response: %+v", resp)

		// Update AAAA record
		_, _, err = client.Zone.SetRRSetRecords(ctx, &hcloud.ZoneRRSet{
			Zone: &hcloud.Zone{Name: zoneName},
			Name: "home",
			Type: hcloud.ZoneRRSetTypeAAAA,
		}, hcloud.ZoneRRSetSetRecordsOpts{
			Records: []hcloud.ZoneRRSetRecord{
				{Value: ipv6},
			},
		})

		if err != nil {
			log.Printf("Failed to update AAAA record: %+v", err.Error())
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK.\n"))
	})

	log.Println("Server listening on :8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

