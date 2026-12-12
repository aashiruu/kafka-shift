package integrity

import (
	"fmt"
	"sort"
	"strings"
)

// Event represents a row observed in either source or sink PostgreSQL.
type Event struct {
	Pipeline string
	Key      string
	Seq      int64
}

// Report summarizes integrity checks across all pipelines and keys.
type Report struct {
	TotalSourceRows int
	TotalSinkRows   int
	Lost            []Event
	Duplicates      []Event
	OutOfOrder      []Event
}

// HasProblems returns true if any lost, duplicated, or out-of-order events were found.
func (r Report) HasProblems() bool {
	return len(r.Lost) > 0 || len(r.Duplicates) > 0 || len(r.OutOfOrder) > 0
}

// Summary returns a single line suitable for logs and verification docs.
func (r Report) Summary() string {
	return fmt.Sprintf(
		"source=%d sink=%d lost=%d duplicates=%d out_of_order=%d",
		r.TotalSourceRows,
		r.TotalSinkRows,
		len(r.Lost),
		len(r.Duplicates),
		len(r.OutOfOrder),
	)
}

type streamKey struct {
	pipeline string
	key      string
}

func (k streamKey) String() string {
	return k.pipeline + ":" + k.key
}

// Evaluate compares source events against sink events and detects loss, duplicates,
// and per-key sequence regressions in arrival order.
func Evaluate(sourceEvents []Event, sinkEvents []Event) Report {
	rep := Report{
		TotalSourceRows: len(sourceEvents),
		TotalSinkRows:   len(sinkEvents),
	}

	sourceByStream := make(map[streamKey]map[int64]bool)
	var allStreams []streamKey
	seenStream := make(map[streamKey]bool)

	for _, ev := range sourceEvents {
		sk := streamKey{pipeline: ev.Pipeline, key: ev.Key}
		if !seenStream[sk] {
			seenStream[sk] = true
			allStreams = append(allStreams, sk)
		}
		if sourceByStream[sk] == nil {
			sourceByStream[sk] = make(map[int64]bool)
		}
		sourceByStream[sk][ev.Seq] = true
	}

	sinkCounts := make(map[streamKey]map[int64]int)
	lastSeqByStream := make(map[streamKey]int64)
	hasLastSeq := make(map[streamKey]bool)

	for _, ev := range sinkEvents {
		sk := streamKey{pipeline: ev.Pipeline, key: ev.Key}
		if !seenStream[sk] {
			seenStream[sk] = true
			allStreams = append(allStreams, sk)
		}
		if sinkCounts[sk] == nil {
			sinkCounts[sk] = make(map[int64]int)
		}
		sinkCounts[sk][ev.Seq]++
		if sinkCounts[sk][ev.Seq] > 1 {
			rep.Duplicates = append(rep.Duplicates, ev)
		}

		if hasLastSeq[sk] && ev.Seq < lastSeqByStream[sk] {
			rep.OutOfOrder = append(rep.OutOfOrder, ev)
		}
		lastSeqByStream[sk] = ev.Seq
		hasLastSeq[sk] = true
	}

	sort.Slice(allStreams, func(i, j int) bool {
		return allStreams[i].String() < allStreams[j].String()
	})

	for _, sk := range allStreams {
		srcSeqs := sourceByStream[sk]
		if len(srcSeqs) == 0 {
			continue
		}
		var seqs []int64
		for s := range srcSeqs {
			seqs = append(seqs, s)
		}
		sort.Slice(seqs, func(i, j int) bool { return seqs[i] < seqs[j] })

		for _, s := range seqs {
			if sinkCounts[sk][s] == 0 {
				rep.Lost = append(rep.Lost, Event{
					Pipeline: sk.pipeline,
					Key:      sk.key,
					Seq:      s,
				})
			}
		}
	}

	return rep
}

// FormatProblems returns human-readable lines for any detected issues.
func FormatProblems(rep Report) string {
	var lines []string
	for _, e := range rep.Lost {
		lines = append(lines, fmt.Sprintf("LOST pipeline=%s key=%s seq=%d", e.Pipeline, e.Key, e.Seq))
	}
	for _, e := range rep.Duplicates {
		lines = append(lines, fmt.Sprintf("DUPLICATE pipeline=%s key=%s seq=%d", e.Pipeline, e.Key, e.Seq))
	}
	for _, e := range rep.OutOfOrder {
		lines = append(lines, fmt.Sprintf("OUT_OF_ORDER pipeline=%s key=%s seq=%d", e.Pipeline, e.Key, e.Seq))
	}
	return strings.Join(lines, "\n")
}
