package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Requester mentions: a reply posts as you, so a colleague who asked gets no notification unless the reply @-mentions
// them. When the daemon hands a request to a session it records who sent it, per thread (latest wins), and a reply
// into that thread starts with their mention. Your own requests record you, and you are never mentioned, so a
// colleague's question followed by yours in the same thread stops tagging them. SLACK_MENTION_REQUESTER=0 turns it off.
//
// Like engaged.log this is a small append-only file in the state dir, because `say` runs as its own process.

type requesterLog struct {
	mu   sync.Mutex
	path string
}

const requesterKeep = 500

func newRequesterLog(stateDir string) *requesterLog {
	return &requesterLog{path: filepath.Join(stateDir, "requesters.log")}
}

// note records that user's message in channel/threadTS was just handed to a session.
func (l *requesterLog) note(channel, threadTS, user string) {
	if l == nil || channel == "" || threadTS == "" || user == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = fmt.Fprintf(f, "%s/%s\t%s\n", channel, threadTS, user)
}

// latest returns the last requester recorded for channel/threadTS ("" if none), trimming the file as it goes.
func (l *requesterLog) latest(channel, threadTS string) string {
	if l == nil || threadTS == "" {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := os.Open(l.path)
	if err != nil {
		return ""
	}
	key := channel + "/" + threadTS
	var last string
	var lines []string
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		lines = append(lines, line)
		if k, v, ok := strings.Cut(line, "\t"); ok && k == key {
			last = v
		}
	}
	f.Close()
	if len(lines) > requesterKeep*2 {
		_ = os.WriteFile(l.path, []byte(strings.Join(lines[len(lines)-requesterKeep:], "\n")+"\n"), 0o600)
	}
	return last
}

// noteRequester records who a just-delivered request came from (meta "requester"), keyed by its thread.
func (b *bridge) noteRequester(meta map[string]string) {
	b.requesters.note(meta["channel"], threadOf(meta), meta["requester"])
}

// mentionRequester puts the thread's latest requester's mention at the front of a reply, unless that's you, the
// reply already mentions them, or it's turned off.
func (b *bridge) mentionRequester(channel, threadTS, text string) string {
	if !b.mentionRequesters {
		return text
	}
	return withMention(stripReplyPrefix(text), b.requesters.latest(channel, threadTS), b.selfID)
}

func withMention(text, user, self string) string {
	if user == "" || user == self || strings.Contains(text, "<@"+user+">") || strings.Contains(text, "<@"+user+"|") {
		return text
	}
	return "<@" + user + "> " + text
}
