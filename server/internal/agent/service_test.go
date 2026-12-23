package agent

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/shensiying/hok_viking_bot/server/internal/openviking"
)

const firstQuestion = "这篇李白玩法资料能用来学出装吗？"

type searchFunc func(context.Context, openviking.SearchRequest) ([]openviking.Evidence, error)

func (f searchFunc) Search(ctx context.Context, req openviking.SearchRequest) ([]openviking.Evidence, error) {
	return f(ctx, req)
}

func newTestService(f searchFunc) *Service { return New(f) }

func TestSearchContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := newTestService(func(actual context.Context, req openviking.SearchRequest) ([]openviking.Evidence, error) {
		if actual != ctx || req != (openviking.SearchRequest{Query: firstQuestion, GameVersion: "TEST_VERSION"}) {
			t.Fatalf("unexpected search: %+v", req)
		}
		cancel()
		return []openviking.Evidence{demoEvidence()}, nil
	})
	got, err := s.Ask(ctx, AskInput{"s001", "  " + firstQuestion + "  "})
	if !errors.Is(err, context.Canceled) || got.AnswerID != "" {
		t.Fatal(got, err)
	}
}

func TestUnrelatedEvidence(t *testing.T) {
	s := newTestService(func(context.Context, openviking.SearchRequest) ([]openviking.Evidence, error) {
		return []openviking.Evidence{{KnowledgeID: "other", Title: "无关知识"}}, nil
	})
	got, err := s.Ask(context.Background(), AskInput{"s001", firstQuestion})
	if err != nil || len(got.Citations) != 0 || len(got.Suggestions) != 0 {
		t.Fatal(got, err)
	}
}

func TestRejectBeforeSearch(t *testing.T) {
	s := newTestService(func(context.Context, openviking.SearchRequest) ([]openviking.Evidence, error) {
		t.Fatal("unexpected search")
		return nil, nil
	})
	for _, in := range []AskInput{{"s001", " \t\n　"}, {"", "hello"}, {"s001", strings.Repeat("问", 2001)}} {
		if _, err := s.Ask(context.Background(), in); !errors.Is(err, ErrInvalidInput) {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.Ask(ctx, AskInput{"s1", "hello"}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestMissingRetriever(t *testing.T) {
	got, err := New(nil).Ask(t.Context(), AskInput{"s2", firstQuestion})
	if err == nil || got.AnswerID != "" {
		t.Fatal(got, err)
	}
}

func TestNoEvidence(t *testing.T) {
	// Without the test alias, the full question does not match the fixture.
	retriever, err := openviking.NewFixedRetriever(openviking.FixedOptions{})
	if err != nil {
		t.Fatal(err)
	}
	s := New(retriever)
	got, err := s.Ask(context.Background(), AskInput{"s2", firstQuestion})
	if err != nil || got.Conclusion == "" || got.SessionID != "s2" || got.Citations == nil || len(got.Citations) != 0 {
		t.Fatal(got, err)
	}
}

func TestInvalidCitation(t *testing.T) {
	_, err := assemble("s1", answerDraft{evidenceIDs: []string{"e999"}}, map[string]openviking.Evidence{"e1": demoEvidence()})
	if !errors.Is(err, ErrInvalidCitation) {
		t.Fatal(err)
	}
}

func demoEvidence() openviking.Evidence {
	return openviking.Evidence{KnowledgeID: "k001", Title: "测试用：李白英雄玩法", GameVersion: "TEST_VERSION", Revision: 1}
}

func TestDemoSourceMustMatch(t *testing.T) {
	upper, version, rev := demoEvidence(), demoEvidence(), demoEvidence()
	upper.KnowledgeID = "K001"
	version.GameVersion = "other"
	rev.Revision = 2
	if sources := selectDemoEvidence(firstQuestion, []openviking.Evidence{upper, version, rev}); len(sources) != 0 {
		t.Fatal(sources)
	}
}

func TestSearchFailureStopsAnswer(t *testing.T) {
	for _, cause := range []error{openviking.ErrUpstreamTimeout, openviking.ErrUnavailable, context.Canceled} {
		s := newTestService(func(context.Context, openviking.SearchRequest) ([]openviking.Evidence, error) {
			return nil, cause
		})
		a, err := s.Ask(t.Context(), AskInput{SessionID: "s001", Question: firstQuestion})
		if !errors.Is(err, cause) || a.AnswerID != "" || len(a.Citations) > 0 {
			t.Fatalf("cause=%v answer=%+v err=%v", cause, a, err)
		}
	}
}

func TestOnlySelectedEvidenceIsCited(t *testing.T) {
	hit := demoEvidence()
	hit.Title = "来自本轮检索的标题"
	s := newTestService(func(context.Context, openviking.SearchRequest) ([]openviking.Evidence, error) {
		return []openviking.Evidence{{KnowledgeID: "other", Score: 1}, hit}, nil
	})
	a, err := s.Ask(t.Context(), AskInput{SessionID: "s001", Question: firstQuestion})
	if err != nil || len(a.Citations) != 1 || a.Citations[0].Title != hit.Title {
		t.Fatal(a, err)
	}
}
