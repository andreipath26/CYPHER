# Localization plan

## Current state

CYPHER's source language is English. The first implementation pass adds a persisted language preference, an English-fallback catalog interface, document-language metadata that stays English until a locale is marked complete, and font/layout readiness. Non-English catalogs are not yet translated; selecting a planned locale must be labeled clearly as using English fallback.

The first catalog scaffold currently uses the English source phrase as its lookup key. Before adding translated entries, move interface copy to durable namespaced keys and add parameterized formatting for dynamic values. Keep UI labels explicitly distinguishable from authored records and player text; the current empty catalogs make the generic lookup inert, but translations should not be applied to canonical evidence text by phrase matching.

Localization is a foundation task, not a change to the story canon. Stable action IDs, file paths, case/source IDs, evidence bytes, hashes, save keys and validation results remain language-neutral. Localized presentation text must be keyed by those stable identifiers and must never replace or alter the canonical bytes used for evidence, provenance, reports or composite proofs. Names, places and codename spelling remain authored canon unless the localization guide explicitly supplies a display form.

## Language order

Use Steam's November 2026 Windows client-language survey as a discovery signal, not a sales forecast: Simplified Chinese 23.17%, Russian 10.65%, Spanish (Spain) 4.93%, Brazilian Portuguese 4.53%, German 2.89%, French 2.48%, Japanese 2.35%, Polish 1.84%, Korean 1.36%, Turkish 1.34% and Traditional Chinese 1.33%. The figures describe survey respondents' client language, not game demand or purchase conversion. Compare them with CYPHER's own store-page visits, wishlists, sales and player requests before commissioning each full translation.

Recommended first full-text wave after English copy is stable:

1. Simplified Chinese (`zh-CN`)
2. Russian (`ru`)
3. Spanish (Spain) (`es`), with a later Latin American review if analytics justify it
4. Brazilian Portuguese (`pt-BR`)
5. German (`de`)

French (`fr`), Japanese (`ja`) and Korean (`ko`) are the next candidates. Add Traditional Chinese or other locales when store and community evidence supports the work. Steam supports both store-page localization and in-game language support; both should be prepared, then prioritized using actual audience data.

## Translation sequence

1. Keep English canonical copy under source control and give each UI string a durable namespaced key. The current scaffold uses English phrases provisionally; replace those lookups before translations are commissioned. Never key strings by translated value.
2. Localize the desktop interface, settings, onboarding, accessibility labels and system guidance first.
3. Lock and review the English narrative, authored dialogue and operation content before translating them. Use a professional translator familiar with investigative fiction, plus an independent in-context review for each language.
4. Localize story text as presentation overlays keyed by stable content IDs. Keep evidence record bytes and hashes unchanged; show an explicit original-language view when a translated rendering is available.
5. Review CJK glyph coverage, Cyrillic and diacritic rendering, line wrapping, text expansion, keyboard input, search behavior, dates and number formatting on every supported desktop platform.
6. Ship a language only when its UI/story coverage, font coverage, layout review and native-language play review are complete. Do not claim partial coverage as full localization.

## References

- [Steam Hardware & Software Survey — November 2026](https://store.steampowered.com/hwsurvey/Steam-Hardware-Software-Survey-Welcome-to-Steam?platform=pc)
- [Steamworks: Localization and Languages](https://partner.steamgames.com/doc/store/localization)
- [Steamworks: Supported languages](https://partner.steamgames.com/doc/store/localization/languages)
