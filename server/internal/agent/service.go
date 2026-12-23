// Package agent provides the first-stage question and answer demo.
package agent

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/shensiying/hok_viking_bot/server/internal/openviking"
)

const maxQuestionRunes = 2000

type AskInput struct {
	SessionID string
	Question  string
}

func (in AskInput) valid() bool {
	question := strings.TrimSpace(in.Question)
	return strings.TrimSpace(in.SessionID) != "" && question != "" && utf8.RuneCountInString(question) <= maxQuestionRunes
}

type Answer struct {
	SessionID   string     `json:"session_id"`
	AnswerID    string     `json:"answer_id"`
	Conclusion  string     `json:"conclusion"`
	Suggestions []string   `json:"suggestions"`
	Risks       []string   `json:"risks"`
	Citations   []Citation `json:"citations"`
}

type Citation struct {
	KnowledgeID string `json:"knowledge_id"`
	Title       string `json:"title"`
	GameVersion string `json:"game_version"`
	Revision    int    `json:"revision"`
}

var (
	ErrInvalidInput    = errors.New("agent: invalid session ID or question")
	ErrInvalidCitation = errors.New("agent: invalid evidence reference")
)

type Service struct {
	retriever openviking.KnowledgeRetriever
}

func New(retriever openviking.KnowledgeRetriever) *Service {
	return &Service{retriever: retriever}
}

const demoGameVersion = "TEST_VERSION"

// Ask processes one turn after the caller verifies session ownership.
func (s *Service) Ask(ctx context.Context, in AskInput) (Answer, error) {
	in.Question = strings.TrimSpace(in.Question)
	if !in.valid() {
		return Answer{}, ErrInvalidInput
	}
	if err := ctx.Err(); err != nil {
		return Answer{}, err
	}
	if s.retriever == nil {
		return Answer{}, errors.New("agent: missing retriever")
	}
	sources, err := s.retriever.Search(ctx, openviking.SearchRequest{
		Query:       in.Question,
		GameVersion: demoGameVersion,
	})
	if err != nil {
		return Answer{}, fmt.Errorf("agent: search: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return Answer{}, err
	}

	selected := selectDemoEvidence(in.Question, sources)
	draft := fixedDraft(in.Question, len(selected) > 0)
	return assemble(in.SessionID, draft, selected)
}

// Only the demo article supports this canned answer. Ignore unrelated hits.
func selectDemoEvidence(question string, sources []openviking.Evidence) map[string]openviking.Evidence {
	if question == "这篇李白玩法资料能用来学出装吗？" {
		for _, src := range sources {
			if src.KnowledgeID == "k001" && src.GameVersion == demoGameVersion && src.Revision == 1 {
				return map[string]openviking.Evidence{"e1": src}
			}
		}
	}
	return nil
}

type answerDraft struct {
	conclusion  string
	suggestions []string
	risks       []string
	evidenceIDs []string
}

func fixedDraft(question string, hasEvidence bool) answerDraft {
	if !hasEvidence {
		prompt := "现有资料不足以回答这个问题。请补充英雄和具体局势。"
		if question == "那他的技能怎么连招？" {
			prompt = "目前没有可核实的李白连招资料。你想了解清野还是团战时的连招？"
		}
		return answerDraft{conclusion: prompt, suggestions: []string{}, risks: []string{}}
	}
	return answerDraft{
		conclusion:  "这篇李白资料仅用于接口联调，没有可供参考的出装建议。",
		suggestions: []string{"点击引用查看测试条目。", "学习出装时请查阅适用于当前游戏版本的正式攻略。"},
		risks:       []string{"将测试数据当作真实攻略可能导致误判。"},
		evidenceIDs: []string{"e1"},
	}
}

func assemble(sessionID string, draft answerDraft, sources map[string]openviking.Evidence) (Answer, error) {
	citations := make([]Citation, 0, len(draft.evidenceIDs))
	for _, id := range draft.evidenceIDs {
		source, ok := sources[id]
		if !ok || strings.TrimSpace(source.KnowledgeID) == "" || strings.TrimSpace(source.Title) == "" ||
			strings.TrimSpace(source.GameVersion) == "" || source.Revision < 1 {
			return Answer{}, ErrInvalidCitation
		}
		citations = append(citations, Citation{
			KnowledgeID: source.KnowledgeID,
			Title:       source.Title,
			GameVersion: source.GameVersion,
			Revision:    source.Revision,
		})
	}
	return Answer{
		SessionID:   sessionID,
		AnswerID:    rand.Text(),
		Conclusion:  draft.conclusion,
		Suggestions: draft.suggestions,
		Risks:       draft.risks,
		Citations:   citations,
	}, nil
}
