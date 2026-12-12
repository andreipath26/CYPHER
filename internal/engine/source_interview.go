package engine

import "strings"

type sourceInterviewIntent uint8

const (
	interviewContext sourceInterviewIntent = iota
	interviewMeaning
	interviewCorroboration
	interviewMotive
	interviewCounterEvidence
)

func classifySourceInterview(question string) sourceInterviewIntent {
	q := " " + strings.Join(words(question), " ") + " "
	contains := func(phrases ...string) bool {
		for _, phrase := range phrases {
			if strings.Contains(q, " "+phrase+" ") {
				return true
			}
		}
		return false
	}
	if contains("what would change your mind", "what would convince you", "what evidence would convince you", "what else would you need", "what would make this stronger", "what would challenge this", "what would contradict this", "what would disprove this") {
		return interviewCounterEvidence
	}
	if contains("motive", "intent", "why") {
		return interviewMotive
	}
	if contains("corroborate", "corroboration", "independent", "verify", "verified", "compare", "comparison", "confirm", "confirmation") {
		return interviewCorroboration
	}
	if contains("prove", "proves", "proof", "mean", "means", "meaning", "conclude", "conclusion", "establish", "establishes", "implication", "imply") {
		return interviewMeaning
	}
	return interviewContext
}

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

	intent := classifySourceInterview(question)
	switch contactID {
	case "vance":
		switch intent {
		case interviewCounterEvidence:
			return "This " + origin + " record gives one account: " + observation + " To change my assessment, I would need a separately held source with its own custody trail that tests the same point. A duplicate or a theory about motive would not be enough. This is not a verified finding."
		case interviewMotive:
			return "The observed " + origin + " record says: " + observation + " That describes a recorded event; motive is a separate inference, and this copy alone doesn't establish it. This is not a verified finding."
		case interviewMeaning:
			return "The narrowest conclusion is the one the " + origin + " record actually supports: " + observation + " Anything beyond that needs another source. This is not a verified finding."
		case interviewCorroboration:
			return "Treat the " + origin + " record as one account: " + observation + " I would compare it with a genuinely independent record before relying on it. This is not a verified finding."
		default:
			return "The observed " + origin + " record says: " + observation + " Keep the source's observation separate from a profile or conclusion. This is not a verified finding."
		}
	case "shaw":
		switch intent {
		case interviewCounterEvidence:
			return "The " + origin + " entry says: " + observation + " Bring me a genuinely independent original and its provenance so we can compare dates and wording. Another copy of this entry only repeats the same account. This is not a verified finding."
		case interviewMotive:
			return "The " + origin + " entry says: " + observation + " That's the record of an event, not an answer about anybody's motive. Don't let a tidy explanation outrun the paperwork. This is not a verified finding."
		case interviewMeaning:
			return "Read the " + origin + " entry literally: " + observation + " It establishes what its author recorded. It doesn't establish the parts left outside this copy. This is not a verified finding."
		case interviewCorroboration:
			return "This " + origin + " copy records: " + observation + " Find an independently held original, then compare dates and wording. Two copies of the same account are still one account. This is not a verified finding."
		default:
			return "Read the entry literally: " + observation + " This copy establishes what its author recorded, not what an official summary may have left out. Compare an independent original before relying on it. This is not a verified finding."
		}
	case "ruiz":
		switch intent {
		case interviewCounterEvidence:
			return "The " + origin + " copy records: " + observation + " I would look for a separately sourced ledger, receipt, or custody record that bears on that claim, and keep both provenance trails. A second copy from the same origin would not change the assessment. This is not a verified finding."
		case interviewMotive:
			return "The " + origin + " record is attributed to its stated source and says: " + observation + " It doesn't identify a person's motive. Keep that question separate from the documented event. This is not a verified finding."
		case interviewMeaning:
			return "For the record, the " + origin + " copy states: " + observation + " That is the limit of what this document establishes by itself. This is not a verified finding."
		case interviewCorroboration:
			return "The " + origin + " copy states: " + observation + " Before anyone relies on it, match it against a separately sourced record and retain both provenance trails. This is not a verified finding."
		default:
			return "The record is attributed to " + origin + " and states: " + observation + " That does not, by itself, establish who benefited, who authorized it, or whether the claim is true. This is not a verified finding."
		}
	default:
		return "The observed record says: " + observation + " Compare it with an independent source. This is not a verified finding."
	}
}
