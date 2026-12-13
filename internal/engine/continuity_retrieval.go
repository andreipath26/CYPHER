package engine

import (
	"sort"
	"strings"
)

// topiclessSocialRecall recognizes a small set of explicit, ordinary
// conversation-recall prompts that do not name a topic. It deliberately does
// not broaden neural eligibility; PlanDialogue calls it only after the normal
// ordinaryDialogue gate has accepted the current request.
func topiclessSocialRecall(q string) bool {
	switch strings.Join(words(q), " ") {
	case "what were we covering again",
		"what were we covering",
		"what was the topic again",
		"what was the topic",
		"remind me what the topic was",
		"remind me where we left off",
		"where did we leave off",
		"what were we on about":
		return true
	default:
		return false
	}
}

// latestRetainedTopicPair supplies one bounded, already-retained social pair
// when a recall prompt has no lexical topic to search for. The newest two
// prior turns are left to the ordinary recent-context projection. A result is
// eligible only when its saved player and handler text still pass the social
// context filter, so mission or system material cannot enter through this
// fallback.
func latestRetainedTopicPair(s State) (ChatTurn, bool) {
	if s.Marlowe == nil || s.Apps == nil || s.Marlowe.Turn < 2 {
		return ChatTurn{}, false
	}
	topics := make([]Episode, 0, len(s.Marlowe.Episodes))
	for _, episode := range s.Marlowe.Episodes {
		topics = append(topics, episode)
	}
	sort.Slice(topics, func(i, j int) bool {
		if topics[i].Last == topics[j].Last {
			return topics[i].Topic < topics[j].Topic
		}
		return topics[i].Last > topics[j].Last
	})
	for _, episode := range topics {
		if episode.Last == 0 || episode.Last > s.Marlowe.Turn || s.Marlowe.Turn-episode.Last < 2 {
			continue
		}
		turn, ok := retainedTurn(s, episode.Last, s.Marlowe.Turn)
		if !ok || !contextualPair(turn) || lexicalTopic(turn.Player) != episode.Topic {
			continue
		}
		return turn, true
	}
	return ChatTurn{}, false
}
