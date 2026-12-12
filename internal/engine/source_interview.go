package engine

import "strings"

// interpretObservedSource accepts only the case source already selected,
// observed, and integrity-checked by worldAction. It deliberately has no
// State parameter and performs no lookup, so an interview cannot inspect a
// second record or reveal material outside the player's shared source.
func interpretObservedSource(contactID string, source CaseSource, question string) string {
	if sensitiveTopic(question) {
		switch contactID {
		case "vance":
			return "I can't infer that from this record. A profile needs evidence, and sealed material stays sealed. This is not a verified finding."
		case "shaw":
			return "That isn't in the record you shared. I'm not going to fill the gap with a story. This is not a verified finding."
		case "ruiz":
			return "That goes beyond this record and our arrangement. I won't invent an answer. This is not a verified finding."
		}
	}

	observation := strings.TrimSpace(source.Observation)
	origin := strings.TrimSpace(source.Origin)
	if observation == "" || origin == "" {
		return "I can't give a useful interpretation of this copy. Preserve it and seek an independent record. This is not a verified finding."
	}

	questionWords := " " + strings.Join(words(question), " ") + " "
	switch contactID {
	case "vance":
		if strings.Contains(questionWords, " motive ") || strings.Contains(questionWords, " intent ") || strings.Contains(questionWords, " why ") {
			return "The observed " + origin + " record says: " + observation + " That describes a recorded event; motive is a separate inference, and this copy alone doesn't establish it. This is not a verified finding."
		}
		return "The observed " + origin + " record says: " + observation + " Keep the source's observation separate from a profile or conclusion. This is not a verified finding."
	case "shaw":
		return "Read the entry literally: " + observation + " This copy establishes what its author recorded, not what an official summary may have left out. Compare an independent original before relying on it. This is not a verified finding."
	case "ruiz":
		return "The record is attributed to " + origin + " and states: " + observation + " That does not, by itself, establish who benefited, who authorized it, or whether the claim is true. This is not a verified finding."
	default:
		return "The observed record says: " + observation + " Compare it with an independent source. This is not a verified finding."
	}
}
