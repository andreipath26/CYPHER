package engine

// G08 closes the selected launch campaign. The authored evidence remains
// fictional and local; each required deduction has independently sufficient
// records from separate origins.
var g08Operations = []campaignOperationSpec{
	{
		ID: "m18-glass-house", Slug: "glass-house", Title: "The Glass House", Location: "The Hague",
		Brief: "An oversight panel approved a sealed transfer shortly before an independent witness withdrew. Establish what the panel authorized, verify the witness's account without exposing their identity, and choose what the Bureau may receive.",
		Conclusion: "The panel approved an evidence transfer while preserving the independent witness's identity. The approval did not authorize disclosure of that identity.",
		BudgetMS: 45 * 60 * 1000,
		Sources: []campaignSourceSpec{
			{ID: "minutes-copy", Host: "oversight.example", File: "committee-minutes.txt", Text: "Oversight Committee — sealed minutes\nMotion 6B authorizes transfer of the NIGHTINGALE evidence index to a cleared reviewer. Witness W-14 is to remain unnamed in all distribution copies.\n", Finding: "M18A", Observation: "The minutes authorize transfer of an evidence index while withholding the witness's name.", Origin: "sealed-minutes"},
			{ID: "clerk-register", Host: "registry.example", File: "motion-register.txt", Text: "Registrar's motion register — entry 6B\nFiled at 16:42. Distribution class: cleared reviewer. Protected annex: W-14 identity withheld. No witness-identification release is recorded.\n", Finding: "M18B", Observation: "An independent filing records the same restricted authorization and no identity release.", Origin: "registrar-filing"},
			{ID: "custody-ledger", Host: "custody.example", File: "transfer-ledger.txt", Text: "Evidence custody ledger\nIndex package GH-6B was prepared for the cleared-review channel. The witness-name field was removed before sealing; checksum receipt GH-8841 was issued.\n", Finding: "M18C", Observation: "The custody ledger records a prepared index package with the witness field removed.", Origin: "custody-ledger"},
			{ID: "receipt-copy", Host: "courier.example", File: "delivery-receipt.txt", Text: "Independent courier receipt\nPackage GH-6B received by the cleared-review desk. Seal GH-8841 intact. Payload manifest lists an evidence index and no protected identity annex.\n", Finding: "M18D", Observation: "The courier receipt independently confirms intact delivery without the protected identity annex.", Origin: "courier-receipt"},
			{ID: "vance-board-note", Host: "review-board.example", File: "sealed-review-note.txt", Text: "INDEPENDENT REVIEW BOARD / INCIDENT 4C\nThe field operation led by Dr. Elias Vance ended with civilian casualties. The authorization file is retained under sealed personnel review. This copy records that authorization existed before deployment; the signatory field is withheld.\n", Finding: "M18E", Observation: "The review board records Vance's prior field operation and confirms that its authorization identity remains sealed.", Origin: "independent-review-board"},
			{ID: "vance-authorization-index", Host: "archive-register.example", File: "authorization-index.txt", Text: "ARCHIVE ACCESS INDEX / INCIDENT 4C\nThe deployment order for Dr. Vance's field operation was entered before deployment and later transferred to restricted custody. The released index omits the authorizing officer's name under the active personnel seal. No released record attributes the decision to a named person.\n", Finding: "M18F", Observation: "A separate archive index confirms that the authorization for Vance's operation predates deployment while leaving the officer unnamed.", Origin: "restricted-archive-index"},
		},
		Routes: [][]string{{"minutes-copy", "clerk-register"}, {"custody-ledger", "receipt-copy"}},
		SupplementalRoutes: [][]string{{"vance-board-note", "vance-authorization-index"}},
		Choices: []campaignChoiceSpec{
			{ID: "send-redacted", Label: "Send the approved redacted index", Outcome: "witness-protected"},
			{ID: "hold-index", Label: "Hold the index and request renewed authorization", Outcome: "review-delayed"},
		},
	},
	{
		ID: "m25-insurance-policy", Slug: "insurance-policy", Title: "The Insurance Policy", Location: "Svalbard",
		Brief: "Before the final approach, prepare redundant custody records and determine which recipient is authorized to receive the sealed evidence. A valid checksum establishes integrity, not the recipient's authority.",
		Conclusion: "The sealed evidence has two independently recoverable custody copies, and the authorization names a limited recipient class rather than a personal contact.",
		BudgetMS: 50 * 60 * 1000,
		Sources: []campaignSourceSpec{
			{ID: "vault-custody", Host: "vault.example", File: "custody-plan.txt", Text: "Polar archive custody plan — revision 4\nTwo encrypted custody copies are required before departure. Copy A remains in the station vault; copy B travels with the registered courier. Either copy can restore the evidence manifest.\n", Finding: "M25A", Observation: "The custody plan requires two recoverable copies held through separate channels.", Origin: "archive-plan"},
			{ID: "courier-depot", Host: "depot.example", File: "redundancy-receipt.txt", Text: "Courier depot receipt 91-K\nCopy B accepted into the sealed dispatch locker. Locker number 91-K is independent of the station vault inventory. Manifest digest matches the submitted custody plan.\n", Finding: "M25B", Observation: "A separate depot receipt verifies the second copy is held outside the station vault.", Origin: "depot-receipt"},
			{ID: "authority-register", Host: "authority.example", File: "recipient-authority.txt", Text: "Recipient authorization register\nDirective 44 names the Bureau evidence custodian or the authenticated NIGHTINGALE handler as eligible recipients. A personal address, relay operator, or unverified intermediary is not sufficient authority.\n", Finding: "M25C", Observation: "The authorization names two recipient roles and excludes unverified intermediaries.", Origin: "authority-register"},
			{ID: "legal-copy", Host: "legal.example", File: "directive-filing.txt", Text: "Independent legal filing — Directive 44\nThe evidence packet may be delivered to the Bureau custodian or to the handler after channel authentication. Delivery to any other party suspends the protection undertaking.\n", Finding: "M25D", Observation: "A separate filing confirms the recipient restriction and the authentication condition.", Origin: "legal-filing"},
		},
		Routes: [][]string{{"vault-custody", "courier-depot"}, {"authority-register", "legal-copy"}},
		Choices: []campaignChoiceSpec{
			{ID: "seal-both-copies", Label: "Seal both custody copies and preserve recipient choice", Outcome: "custody-secured"},
			{ID: "release-early", Label: "Release the packet before the second custody receipt", Outcome: "custody-exposed"},
		},
	},
	{
		ID: "m30-arctic-station", Slug: "arctic-station", Title: "The Arctic Station", Location: "Arctic station",
		Brief: "Reach the station, establish the chain of evidence, and confront Pryce with the records. The final choice is yours: report to the Bureau, send the evidence to Kessler, or walk away. No recipient is chosen for you.",
		Conclusion: "The Arctic station records establish the chain, Pryce's confession, and the sale of NIGHTINGALE intelligence. The three evidence pairs must be sealed before any ending is available.",
		BudgetMS: 60 * 60 * 1000, RequireAllRoutes: true, Final: true,
		Reveal: "Pryce admits that he sold the genuine NIGHTINGALE intelligence and arranged the Arctic station cover-up. The confession is corroborated by the payment trail and station arrival record.",
		Sources: []campaignSourceSpec{
			{ID: "station-confession", Host: "station.example", File: "pryce-confession.txt", Text: "Recorded station interview — Pryce\nI sold the original NIGHTINGALE file. The Bureau authorization was forged after the sale. Marlowe refused to certify the false record; Kessler was the original handler. I came here because the station could erase the trail.\n", Finding: "M30A", Observation: "Pryce's recorded statement admits selling the original file and describes the forged authorization.", Origin: "station-interview"},
			{ID: "archive-transcript", Host: "archive.example", File: "interview-transcript.txt", Text: "Independent transcript certification\nThe station recording's indexed passages include Pryce's admission of sale, the forged post-sale authorization, and the attempt to erase the trail. Audio digest AR-5502 matches the preservation copy.\n", Finding: "M30B", Observation: "An independent transcript certification matches the preserved confession recording.", Origin: "transcript-certification"},
			{ID: "payment-journal", Host: "finance.example", File: "transfer-journal.txt", Text: "Intermediary transfer journal\nA payment from Pryce's shell account cleared two days before the NIGHTINGALE archive was reclassified. The amount and reference match the sale instruction retained in the station file.\n", Finding: "M30C", Observation: "The transfer journal places a payment from Pryce's shell account before the archive reclassification.", Origin: "transfer-journal"},
			{ID: "bank-confirmation", Host: "clearing.example", File: "clearing-confirmation.txt", Text: "Clearing house confirmation\nTransfer reference PT-441 settled from the Pryce-controlled account to the archive intermediary. Settlement predates the Bureau's revised authorization entry.\n", Finding: "M30D", Observation: "An independent clearing record corroborates the timing and source of the intermediary payment.", Origin: "clearing-confirmation"},
			{ID: "arrival-log", Host: "station.example", File: "arrival-register.txt", Text: "Station arrivals — restricted register\nPryce arrived under the maintenance delegation after the evidence archive was moved. The manifest assigns the delegation's access credential to the same shell company named in the transfer journal.\n", Finding: "M30E", Observation: "The station register connects Pryce's arrival delegation to the shell company in the payment record.", Origin: "station-arrival-register"},
			{ID: "relay-log", Host: "relay.example", File: "relay-confirmation.txt", Text: "Independent northern relay receipt\nThe station access credential was validated for the maintenance delegation at the recorded arrival time. Relay sequence and weather window match the station's preserved register.\n", Finding: "M30F", Observation: "An independent relay receipt corroborates the delegation's arrival and station access.", Origin: "northern-relay"},
		},
		Routes: [][]string{{"station-confession", "archive-transcript"}, {"payment-journal", "bank-confirmation"}, {"arrival-log", "relay-log"}},
		Choices: []campaignChoiceSpec{
			{ID: "send-bureau", Label: "Seal the evidence and report to the Bureau", Outcome: "ending-bureau"},
			{ID: "send-kessler", Label: "Seal the evidence and send it to Kessler", Outcome: "ending-kessler"},
			{ID: "walk-away", Label: "Walk away — no message, no reply", Outcome: "ending-arctic-walk"},
		},
	},
}
