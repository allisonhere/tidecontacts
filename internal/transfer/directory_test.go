package transfer

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestReadDirectoryUIDsMultiCardAndNoEmail(t *testing.T) {
	folder := t.TempDir()
	text := "BEGIN:VCARD\nVERSION:3.0\nUID:one\nFN:One\nEMAIL:one@example.org\nEMAIL:two@example.org\nEND:VCARD\nBEGIN:VCARD\nVERSION:3.0\nUID:two\nFN:No Email\nADR:;;;Town;;;\nEND:VCARD\n"
	if err := os.WriteFile(filepath.Join(folder, "both.vcf"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := ReadDirectory(context.Background(), folder)
	if err != nil || len(snapshot.Cards) != 2 || len(snapshot.Cards[0].Contact.Methods) != 2 {
		t.Fatal(snapshot, err)
	}
	if snapshot.Cards[0].Key != "uid:one" || snapshot.Cards[1].Contact.DisplayName != "No Email" {
		t.Fatal(snapshot)
	}
	if err := os.WriteFile(filepath.Join(folder, "duplicate.vcf"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDirectory(context.Background(), folder); err == nil {
		t.Fatal("duplicate UIDs accepted")
	}
}

// TestReadDirectoryDropsUnusableWebsiteInsteadOfRejectingCard guards against
// one external, unfixable field (here an ftp:// link, which a bare-domain
// scheme fix can't repair) blocking an entire connected directory's sync —
// the source account, not this app, owns the data, so the field drops
// silently rather than failing the whole card.
func TestReadDirectoryDropsUnusableWebsiteInsteadOfRejectingCard(t *testing.T) {
	folder := t.TempDir()
	text := "BEGIN:VCARD\nVERSION:3.0\nUID:one\nFN:One\nEMAIL:one@example.org\nURL:ftp://files.example.org/\nURL:example.com\nEND:VCARD\n"
	if err := os.WriteFile(filepath.Join(folder, "card.vcf"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := ReadDirectory(context.Background(), folder)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Cards) != 1 {
		t.Fatalf("expected 1 card, got %d", len(snapshot.Cards))
	}
	var websites []string
	for _, m := range snapshot.Cards[0].Contact.Methods {
		if m.Kind == "website" {
			websites = append(websites, m.Value)
		}
	}
	if len(websites) != 1 || websites[0] != "https://example.com" {
		t.Fatalf("expected only the fixable website to survive, got %v", websites)
	}
}

// TestReadDirectoryDropsUnusableEmailInsteadOfRejectingCard guards against a
// blank EMAIL line — for example the vdirsyncer export `EMAIL;TYPE=HOME:` with
// an empty value — rejecting the whole card and importing zero contacts. One
// unusable field drops silently; the rest of the card, and every other card in
// the directory, still imports.
func TestReadDirectoryDropsUnusableEmailInsteadOfRejectingCard(t *testing.T) {
	folder := t.TempDir()
	text := "BEGIN:VCARD\nVERSION:3.0\nUID:one\nFN:One\nEMAIL;TYPE=HOME:\nEMAIL:one@example.org\nEND:VCARD\n"
	if err := os.WriteFile(filepath.Join(folder, "card.vcf"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := ReadDirectory(context.Background(), folder)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Cards) != 1 {
		t.Fatalf("expected 1 card, got %d", len(snapshot.Cards))
	}
	var emails []string
	for _, m := range snapshot.Cards[0].Contact.Methods {
		if m.Kind == "email" {
			emails = append(emails, m.Value)
		}
	}
	if len(emails) != 1 || emails[0] != "one@example.org" {
		t.Fatalf("expected only the non-blank email to survive, got %v", emails)
	}
}

// TestReadDirectoryDropsEveryFieldValidateRejects covers the rest of what a
// real address book exports that Validate refuses: an ADR with every component
// blank, a date-time or free-text date, a second preferred method of one kind
// and an ORG with only a department. None of them may fail the card.
func TestReadDirectoryDropsEveryFieldValidateRejects(t *testing.T) {
	folder := t.TempDir()
	text := "BEGIN:VCARD\nVERSION:3.0\nUID:one\nFN:One\n" +
		"ADR;TYPE=HOME:;;;;;;\nADR;TYPE=WORK:\nADR;TYPE=OTHER:;;1 Main St;Town;;;\n" +
		"BDAY:1985-04-12T00:00:00Z\nANNIVERSARY:sometime in June\n" +
		"EMAIL;TYPE=INTERNET,PREF:one@example.org\nEMAIL;TYPE=INTERNET,PREF:two@example.org\n" +
		"ORG:;Engineering\nEND:VCARD\n"
	if err := os.WriteFile(filepath.Join(folder, "card.vcf"), []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := ReadDirectory(context.Background(), folder)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Cards) != 1 {
		t.Fatalf("expected 1 card, got %d", len(snapshot.Cards))
	}
	c := snapshot.Cards[0].Contact
	if c.Birthday != "1985-04-12" || c.Anniversary != "" {
		t.Fatalf("birthday %q, anniversary %q", c.Birthday, c.Anniversary)
	}
	if len(c.Memberships) != 0 {
		t.Fatalf("nameless organization kept: %v", c.Memberships)
	}
	var streets, preferred []string
	emails := 0
	for _, m := range c.Methods {
		if m.Kind == "address" {
			streets = append(streets, m.Address.Street)
		}
		if m.Kind == "email" {
			emails++
			if m.Preferred {
				preferred = append(preferred, m.Value)
			}
		}
	}
	if len(streets) != 1 || streets[0] != "1 Main St" {
		t.Fatalf("expected only the filled address to survive, got %v", streets)
	}
	if emails != 2 || len(preferred) != 1 || preferred[0] != "one@example.org" {
		t.Fatalf("expected both emails with the first preferred, got %d emails, preferred %v", emails, preferred)
	}
}

// TestReadDirectorySkipsCardWithNothingToShow guards against one card with no
// name and no usable contact method blocking every other card in the folder.
func TestReadDirectorySkipsCardWithNothingToShow(t *testing.T) {
	folder := t.TempDir()
	files := map[string]string{
		"empty.vcf": "BEGIN:VCARD\nVERSION:3.0\nUID:empty\nFN:\nN:;;;;\nEMAIL;TYPE=HOME:\nADR;TYPE=HOME:;;;;;;\nEND:VCARD\n",
		"real.vcf":  "BEGIN:VCARD\nVERSION:3.0\nUID:real\nFN:Real\nEND:VCARD\n",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := ReadDirectory(context.Background(), folder)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Cards) != 1 || snapshot.Cards[0].Contact.DisplayName != "Real" || snapshot.Skipped != 1 {
		t.Fatalf("expected Real imported and 1 skipped, got %d cards, %d skipped", len(snapshot.Cards), snapshot.Skipped)
	}
}

func TestReadDirectoryDoesNotFollowCardSymlinks(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(t.TempDir(), "outside.vcf")
	if err := os.WriteFile(path, []byte("BEGIN:VCARD\nVERSION:3.0\nFN:Outside\nEND:VCARD\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, filepath.Join(folder, "link.vcf")); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDirectory(context.Background(), folder); err == nil {
		t.Fatal("followed symlink")
	}
}
