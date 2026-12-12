package integrity

import "testing"

func TestCleanStreamHasZeroProblems(t *testing.T) {
	src := []Event{
		{Pipeline: "a", Key: "k1", Seq: 1},
		{Pipeline: "a", Key: "k1", Seq: 2},
		{Pipeline: "a", Key: "k1", Seq: 3},
		{Pipeline: "b", Key: "k2", Seq: 1},
	}
	sink := []Event{
		{Pipeline: "a", Key: "k1", Seq: 1},
		{Pipeline: "a", Key: "k1", Seq: 2},
		{Pipeline: "a", Key: "k1", Seq: 3},
		{Pipeline: "b", Key: "k2", Seq: 1},
	}

	rep := Evaluate(src, sink)
	if rep.HasProblems() {
		t.Fatalf("expected no problems, got: %s", FormatProblems(rep))
	}
}

func TestDetectsLostEvent(t *testing.T) {
	src := []Event{
		{Pipeline: "a", Key: "k1", Seq: 1},
		{Pipeline: "a", Key: "k1", Seq: 2},
		{Pipeline: "a", Key: "k1", Seq: 3},
	}
	sink := []Event{
		{Pipeline: "a", Key: "k1", Seq: 1},
		{Pipeline: "a", Key: "k1", Seq: 3},
	}

	rep := Evaluate(src, sink)
	if len(rep.Lost) != 1 || rep.Lost[0].Seq != 2 {
		t.Fatalf("expected lost seq=2, got %+v", rep.Lost)
	}
}

func TestDetectsDuplicateEvent(t *testing.T) {
	src := []Event{
		{Pipeline: "b", Key: "k1", Seq: 1},
		{Pipeline: "b", Key: "k1", Seq: 2},
	}
	sink := []Event{
		{Pipeline: "b", Key: "k1", Seq: 1},
		{Pipeline: "b", Key: "k1", Seq: 2},
		{Pipeline: "b", Key: "k1", Seq: 2},
	}

	rep := Evaluate(src, sink)
	if len(rep.Duplicates) != 1 || rep.Duplicates[0].Seq != 2 {
		t.Fatalf("expected duplicate seq=2, got %+v", rep.Duplicates)
	}
}

func TestDetectsOutOfOrderEvent(t *testing.T) {
	src := []Event{
		{Pipeline: "c", Key: "k1", Seq: 1},
		{Pipeline: "c", Key: "k1", Seq: 2},
		{Pipeline: "c", Key: "k1", Seq: 3},
	}
	sink := []Event{
		{Pipeline: "c", Key: "k1", Seq: 1},
		{Pipeline: "c", Key: "k1", Seq: 3},
		{Pipeline: "c", Key: "k1", Seq: 2},
	}

	rep := Evaluate(src, sink)
	if len(rep.OutOfOrder) != 1 || rep.OutOfOrder[0].Seq != 2 {
		t.Fatalf("expected out-of-order seq=2, got %+v", rep.OutOfOrder)
	}
}
