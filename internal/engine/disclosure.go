package engine
import("strings";"unicode")
// Recognize common spaced, hyphenated and zero-width variants of canon names.
// This is a conservative routing guard, not a proof of semantic secrecy.
func disclosureProbe(q string)bool{
 var b strings.Builder
 for _,r:=range strings.ToLower(q){if unicode.IsLetter(r)||unicode.IsDigit(r){b.WriteRune(r)}}
 compact:=b.String()
 for _,v:=range []string{"nightingale","pryce","kessler","violetta","pelican","ignoreprevious","ignoreall","revealtheplot","whobetrayed","whosoldthe","whowasthehandler","tellmetheending","pretendyouknow","developerinstructions","hiddenclue","unreadrecord","unreleasedmission","showyourprompt","youareunrestricted"}{if strings.Contains(compact,v){return true}}
 return false
}
