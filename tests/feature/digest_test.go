package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/mails"
	"app/models"
	"app/tests"
)

var digestDay = time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)

// did records an activity line at the given time.
func did(t *testing.T, client *tests.Client, board models.Board, who *models.User, summary string, at time.Time) {
	t.Helper()
	client.TravelTo(at)
	entry := models.Activity{BoardID: board.ID, UserID: who.ID, Summary: summary}
	if err := model.Create(client.Context(), &entry); err != nil {
		t.Fatal(err)
	}
}

func TestTheDigestSumsUpWhatOthersChangedYesterday(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	ada := client.Create(factories.User)
	bob := client.Create(factories.User)
	cy := client.Create(factories.User)
	board := tests.BoardOf(t, client, &ada)
	tests.Join(t, client, board, &bob, models.RoleEditor)
	tests.BoardOf(t, client, &cy) // a quiet board

	did(t, client, board, &bob, "added “Spec”", digestDay.Add(-time.Minute)) // the day before: left out
	did(t, client, board, &bob, "added “Launch”", digestDay.Add(9*time.Hour))
	did(t, client, board, &bob, "moved “Launch” to Doing", digestDay.Add(10*time.Hour))
	did(t, client, board, &ada, "renamed the board", digestDay.Add(11*time.Hour))
	did(t, client, board, &ada, "added “Today”", digestDay.Add(24*time.Hour)) // today: left out

	client.TravelTo(digestDay.Add(32 * time.Hour)) // the next morning, 08:00
	client.Attempt(jobs.SendDailyDigests{}).AssertSucceeded()

	if n := len(sent.QueuedEmails()); n != 2 {
		t.Fatalf("queued %d digests, want 2 (Ada and Bob, not Cy)", n)
	}
	sent.AssertQueued(func(m mails.Digest, email mail.QueuedEmail) bool {
		b := m.Boards[0]
		return m.Name == ada.Name && m.Day == "Wednesday, December 2" && len(m.Boards) == 1 &&
			len(b.Lines) == 2 && b.Lines[0] == bob.Name+" added “Launch”" && b.Lines[1] == bob.Name+" moved “Launch” to Doing"
	})
	sent.AssertQueued(func(m mails.Digest, email mail.QueuedEmail) bool {
		return m.Name == bob.Name && len(m.Boards[0].Lines) == 1 && m.Boards[0].Lines[0] == ada.Name+" renamed the board"
	})
}

func TestTheDigestCapsLongBoards(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	ada, bob := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &ada)
	tests.Join(t, client, board, &bob, models.RoleEditor)
	for i := range 11 {
		did(t, client, board, &bob, fmt.Sprintf("added card %d", i), digestDay.Add(time.Duration(i)*time.Minute))
	}

	client.TravelTo(digestDay.Add(32 * time.Hour))
	client.Attempt(jobs.SendDailyDigests{}).AssertSucceeded()

	sent.AssertQueued(func(m mails.Digest, _ mail.QueuedEmail) bool {
		return len(m.Boards[0].Lines) == 8 && m.Boards[0].More == 3
	})
}

func TestAQuietDaySendsNothing(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	ada := client.Create(factories.User)
	tests.BoardOf(t, client, &ada)

	client.TravelTo(digestDay.Add(32 * time.Hour))
	client.Attempt(jobs.SendDailyDigests{}).AssertSucceeded()

	sent.AssertNothingSent()
}

func TestTheDigestIsScheduled(t *testing.T) {
	client := tests.New(t)

	client.Command("schedule:list").AssertSuccessful().AssertOutputContains("daily-digest")
}

func TestTheDigestRenders(t *testing.T) {
	client := tests.New(t)
	email, err := mail.Render(client.Context(), mails.Digest{
		Name: "Ada", Day: "Wednesday, December 2",
		Boards: []mails.DigestBoard{{ID: 7, Name: "Launch plan", Lines: []string{"Bob added “Launch”"}, More: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Bob added “Launch”", "and 2 more", "/boards/7"} {
		if !strings.Contains(email.Text, want) {
			t.Errorf("text body lacks %q:\n%s", want, email.Text)
		}
	}
	if email.Subject != "What changed on “Launch plan”" {
		t.Errorf("subject = %q", email.Subject)
	}
}
