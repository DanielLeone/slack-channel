package main

import "testing"

func TestMentionRequester(t *testing.T) {
	b := &bridge{selfID: "UME", requesters: newRequesterLog(t.TempDir()), mentionRequesters: true}
	if got := b.mentionRequester("C1", "1.1", "hi"); got != "hi" {
		t.Errorf("no requester recorded: got %q", got)
	}

	b.noteRequester(map[string]string{"channel": "C1", "ts": "1.1", "requester": "UDAN"})
	cases := map[string]string{
		"done":                         "<@UDAN> done",
		replyPrefix + "done":           "<@UDAN> done", // marker dropped here; sayTS puts it back in front
		"<@UDAN> already tagged":       "<@UDAN> already tagged",
		"<@UDAN|dan>'s claude, thanks": "<@UDAN|dan>'s claude, thanks",
	}
	for in, want := range cases {
		if got := b.mentionRequester("C1", "1.1", in); got != want {
			t.Errorf("mentionRequester(%q) = %q, want %q", in, got, want)
		}
	}
	if got := b.mentionRequester("C1", "2.2", "other thread"); got != "other thread" {
		t.Errorf("tagged in another thread: %q", got)
	}

	// a reply in a thread (thread_ts set) is keyed by the thread, not the message
	b.noteRequester(map[string]string{"channel": "C1", "ts": "3.3", "thread_ts": "1.1", "requester": "UEVE"})
	if got := b.mentionRequester("C1", "1.1", "x"); got != "<@UEVE> x" {
		t.Errorf("latest requester not used: %q", got)
	}

	// your own request is the latest: never tag yourself
	b.noteRequester(map[string]string{"channel": "C1", "ts": "4.4", "thread_ts": "1.1", "requester": "UME"})
	if got := b.mentionRequester("C1", "1.1", "x"); got != "x" {
		t.Errorf("tagged self: %q", got)
	}

	b.noteRequester(map[string]string{"channel": "C1", "ts": "5.5", "thread_ts": "1.1", "requester": "UDAN"})
	b.mentionRequesters = false
	if got := b.mentionRequester("C1", "1.1", "x"); got != "x" {
		t.Errorf("tagged with SLACK_MENTION_REQUESTER=0: %q", got)
	}
}
