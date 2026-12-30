package claim

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/UnPoilTefal/perimeter/internal/perimeter"
)

// Registre dedie : une source de ticketing se reconnait au role qu'elle
// pourvoit (intention.tickets), quel que soit son adaptateur (#88).
const registreTicketingHTTP = `
version: 1
roles:
  intention.tickets: { source: tickets }
  etat.reel:         { source: appli }
sources:
  tickets:
    adapter: http
    endpoint: "PROJ"
    reliability: measured
    probe: { cmd: "true" }
    query: { cmd: "curl -sf https://tickets.example.org/${arg}" }
  appli:
    adapter: http
    endpoint: "https://appli.example.org"
    reliability: measured
    probe: { cmd: "true" }
`

// proposeTicketing rejoue Propose avec le registre dedie a la place du
// registre partage.
func proposeTicketing(t *testing.T, notes map[string]string) *Result {
	t.Helper()
	c, _ := setup(t, notes)
	rp := filepath.Join(t.TempDir(), perimeter.File)
	if err := os.WriteFile(rp, []byte(registreTicketingHTTP), 0o644); err != nil {
		t.Fatal(err)
	}
	reg, err := perimeter.Load(rp)
	if err != nil {
		t.Fatal(err)
	}
	return Propose(c, reg)
}

func TestLeNomNuDUneSourceDeTicketingNAncrePas(t *testing.T) {
	r := proposeTicketing(t, map[string]string{
		"reference-nom-nu": "Le produit PROJ évolue, sans aucun ticket cité",
	})
	if p, ok := find(r, "reference-nom-nu"); ok && p.Confidence == FromRegistry {
		t.Errorf("aucune proposition registre attendue, obtenu %s sur %q", p.Kind.Name, p.Match)
	}
}

func TestUneCleSAncreSurUneSourceDeTicketingHorsJira(t *testing.T) {
	r := proposeTicketing(t, map[string]string{
		"reference-cle": "PROJ-1234 est toujours en cours.",
	})
	p, ok := find(r, "reference-cle")
	if !ok {
		t.Fatal("une proposition etait attendue")
	}
	if p.Confidence != FromRegistry || p.Kind != KindIssue || p.Match != "PROJ-1234" {
		t.Errorf("cle ancree attendue, obtenu %s/%s sur %q", p.Confidence, p.Kind.Name, p.Match)
	}
	if !strings.Contains(p.Cmd, `arg: "PROJ-1234"`) {
		t.Errorf("la cle complete doit etre reprise comme argument : %q", p.Cmd)
	}
}

func TestLeNomNuLaissePasserLeSignalStructurel(t *testing.T) {
	r := proposeTicketing(t, map[string]string{
		"reference-structurel": "Le produit PROJ lit sa configuration dans ~/.config/x au demarrage.",
	})
	p, ok := find(r, "reference-structurel")
	if !ok {
		t.Fatal("une proposition etait attendue")
	}
	if p.Confidence != Structural || p.Kind != KindPath || p.Match != "~/.config/x" {
		t.Errorf("chemin/structurel attendu, obtenu %s/%s sur %q", p.Kind.Name, p.Confidence, p.Match)
	}
}

func TestLaCouvertureNeCompteQueLaNoteQuiCiteUneCle(t *testing.T) {
	r := proposeTicketing(t, map[string]string{
		"reference-cle":    "PROJ-1234 est toujours en cours.",
		"reference-nom-nu": "Le produit PROJ évolue, sans aucun ticket cité",
	})
	if cov := r.Coverage(); cov != 0.5 {
		t.Errorf("couverture attendue 0.5, obtenue %.3f", cov)
	}
}

func TestUneSourceHorsTicketingSAncreSurSonEndpoint(t *testing.T) {
	r := proposeTicketing(t, map[string]string{
		"reference-appli": "L'application repond sur https://appli.example.org depuis la migration.",
	})
	p, ok := find(r, "reference-appli")
	if !ok {
		t.Fatal("une proposition etait attendue")
	}
	if p.Confidence != FromRegistry || p.Source != "appli" || p.Kind != KindEndpoint {
		t.Errorf("ancrage registre sur l'endpoint attendu, obtenu %s/%s/%s", p.Confidence, p.Source, p.Kind.Name)
	}
}
