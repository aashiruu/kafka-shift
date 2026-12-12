package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/lib/pq"
)

func main() {
	dsn := flag.String("dsn", "", "PostgreSQL connection string")
	pipelinesCSV := flag.String("pipelines", "a,b,c", "Comma-separated pipeline names")
	keysPerPipeline := flag.Int("keys", 10, "Number of distinct keys per pipeline")
	ratePerSec := flag.Float64("rate", 10.0, "Total rows per second across all pipelines")
	duration := flag.Duration("duration", 10*time.Second, "Run duration")
	tablePrefix := flag.String("table-prefix", "events_", "Source table prefix (produces <prefix><a>)")
	flag.Parse()

	if *dsn == "" {
		log.Fatal("missing -dsn")
	}

	db, err := sql.Open("postgres", *dsn)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	var pipelines []string
	for _, p := range strings.Split(*pipelinesCSV, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			pipelines = append(pipelines, p)
		}
	}
	if len(pipelines) == 0 {
		log.Fatal("no valid pipelines specified")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	runCtx, cancel := context.WithTimeout(ctx, *duration)
	defer cancel()

	seqByKey := make(map[string]int64)
	for _, p := range pipelines {
		for k := 1; k <= *keysPerPipeline; k++ {
			key := fmt.Sprintf("k-%03d", k)
			seqByKey[p+":"+key] = 0
		}
	}

	interval := time.Duration(float64(time.Second) / *ratePerSec)
	if interval < time.Millisecond {
		interval = time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var mu sync.Mutex
	var inserted int64
	idx := 0

	for {
		select {
		case <-runCtx.Done():
			fmt.Printf("generator finished: inserted=%d\n", inserted)
			return
		case <-ticker.C:
			mu.Lock()
			p := pipelines[idx%len(pipelines)]
			kNum := ((idx / len(pipelines)) % *keysPerPipeline) + 1
			idx++
			key := fmt.Sprintf("k-%03d", kNum)
			sk := p + ":" + key
			seqByKey[sk]++
			seq := seqByKey[sk]
			mu.Unlock()

			tableName := *tablePrefix + p
			query := fmt.Sprintf(
				"INSERT INTO %s (pipeline, key, seq, payload) VALUES ($1, $2, $3, $4)",
				pq.QuoteIdentifier(tableName),
			)
			payload := fmt.Sprintf("synthetic-%s-%d", key, seq)
			if _, err := db.ExecContext(runCtx, query, p, key, seq, payload); err != nil {
				if runCtx.Err() != nil {
					fmt.Printf("generator stopped: inserted=%d\n", inserted)
					return
				}
				log.Printf("insert failed table=%s pipeline=%s key=%s seq=%d: %v", tableName, p, key, seq, err)
				continue
			}
			inserted++
		}
	}
}
