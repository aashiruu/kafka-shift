package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/aashiruu/kafka-shift/internal/integrity"
	"github.com/lib/pq"
)

func readEvents(ctx context.Context, db *sql.DB, tableName string) ([]integrity.Event, error) {
	query := fmt.Sprintf("SELECT pipeline, key, seq FROM %s ORDER BY id ASC", pq.QuoteIdentifier(tableName))
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []integrity.Event
	for rows.Next() {
		var ev integrity.Event
		if err := rows.Scan(&ev.Pipeline, &ev.Key, &ev.Seq); err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	return events, rows.Err()
}

func main() {
	sourceDSN := flag.String("source-dsn", "", "Source PostgreSQL DSN")
	sinkDSN := flag.String("sink-dsn", "", "Sink PostgreSQL DSN")
	pipelinesCSV := flag.String("pipelines", "a,b,c", "Comma-separated pipeline names")
	sourcePrefix := flag.String("source-prefix", "events_", "Source table prefix")
	sinkPrefix := flag.String("sink-prefix", "events_sink_", "Sink table prefix")
	timeout := flag.Duration("timeout", 15*time.Second, "Query timeout")
	flag.Parse()

	if *sourceDSN == "" || *sinkDSN == "" {
		log.Fatal("missing -source-dsn or -sink-dsn")
	}

	srcDB, err := sql.Open("postgres", *sourceDSN)
	if err != nil {
		log.Fatalf("open source db: %v", err)
	}
	defer srcDB.Close()

	sinkDB, err := sql.Open("postgres", *sinkDSN)
	if err != nil {
		log.Fatalf("open sink db: %v", err)
	}
	defer sinkDB.Close()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	var allSrc, allSink []integrity.Event
	for _, p := range strings.Split(*pipelinesCSV, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		srcEvs, err := readEvents(ctx, srcDB, *sourcePrefix+p)
		if err != nil {
			log.Fatalf("read source %s: %v", *sourcePrefix+p, err)
		}
		sinkEvs, err := readEvents(ctx, sinkDB, *sinkPrefix+p)
		if err != nil {
			log.Fatalf("read sink %s: %v", *sinkPrefix+p, err)
		}
		allSrc = append(allSrc, srcEvs...)
		allSink = append(allSink, sinkEvs...)
	}

	rep := integrity.Evaluate(allSrc, allSink)
	fmt.Println(rep.Summary())
	if rep.HasProblems() {
		fmt.Println(integrity.FormatProblems(rep))
		log.Fatal("integrity check failed")
	}
}
