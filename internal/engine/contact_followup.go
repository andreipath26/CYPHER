package engine

import "strings"

func contactSourceFollowUp(s State, id, question string) string {
	q := " " + strings.Join(words(question), " ") + " "
	asksAboutEarlier := false
	for _, phrase := range []string{
		"last record", "earlier record", "that record", "previous record",
		"last source", "earlier source", "previous source", "what i showed",
		"what i shared", "record i shared", "source i shared", "what we discussed",
	} {
		if strings.Contains(q, " "+phrase+" ") {
			tasksAboutEarlier = true
			break
		}
	}
	if !tasksAboutEarlier || s.World == nil {
		return ""
	}

	messages := s.World.Contacts[id].Messages
	for i := len(messages) - 1; i >= 0; i-- {
		message := messages[i]
		if message.Sender != id || message.Source == "" || !contactSourceWasObserved(s, message.Source) {
			continue
		}
		switch id {
		case "vance":
			return "Earlier, you showed me " + message.Source + ". I can revisit what that record alone supports; it still needs independent corroboration, and I won't infer motive from it."
		case "shaw":
			return "The last shared record was " + message.Source + ". Compare another account's original wording and provenance; don't let my memory replace the copy."
		case "ruiz":
			return "We discussed " + message.Source + ". I can help assess its source and chain, but a second copy from the same origin will not make it independent."
		}
	}
	return ""
}

func contactSourceWasObserved(s State, sourceID string) bool {
	if s.Investigation != nil {
		if source, ok := caseSource(s.Investigation, sourceID, false); ok && s.Investigation.Reads[source.ID] && checkArtifact(s, source) {
			return true
		}
	}
	for _, archived := range s.CaseArchive {
		for _, artifact := range archived.Artifacts {
			if artifact.ID == sourceID {
				return true
			}
		}
	}
	return false
}
