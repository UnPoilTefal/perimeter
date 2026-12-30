package resolution

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/UnPoilTefal/perimeter/internal/perimeter"
)

// isole neutralise tout registre ambiant de la machine et rend un corpus
// designe par chemin, sans registre au-dessus de lui ni du repertoire courant.
func isole(t *testing.T) (corpusDir string) {
	t.Helper()
	corpusDir, _ = corpusEtRegistre(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv(perimeter.EnvVar, "")
	t.Chdir(t.TempDir())
	return corpusDir
}

// ecarte verifie qu'un registre ambiant est signale par une note unique, et
// qu'il ne pilote pas le corpus.
func ecarte(t *testing.T, corpusDir string, attendus ...string) {
	t.Helper()
	c, reg, warnings, err := Resolve(corpusDir, "")
	if err != nil {
		t.Fatalf("resolution : %v", err)
	}
	if reg != nil {
		t.Error("un registre ambiant ne doit pas piloter un corpus designe par chemin")
	}
	if got := c.Config.Policy.IndexHook; got != "derived" {
		t.Errorf("les defauts doivent s'appliquer, index_hook = %q", got)
	}
	if len(warnings) != 1 {
		t.Fatalf("attendu exactement une note, obtenu %v", warnings)
	}
	for _, a := range attendus {
		if !strings.Contains(warnings[0], a) {
			t.Errorf("la note doit contenir %q, obtenu :\n%s", a, warnings[0])
		}
	}
}

func TestLeRegistreDeLEmplacementUtilisateurEcarteEstSignale(t *testing.T) {
	corpusDir := isole(t)
	xdg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", xdg)
	regPath := posePerimetre(t, filepath.Join(xdg, "perimeter", perimeter.File))

	ecarte(t, corpusDir, "emplacement utilisateur", regPath, "--perimeter "+regPath)
}

func TestLeRegistreTrouveEnRemontantEcarteEstSignale(t *testing.T) {
	corpusDir := isole(t)
	depot := t.TempDir()
	posePerimetre(t, filepath.Join(depot, perimeter.File))
	sous := filepath.Join(depot, "memoire")
	t.Chdir(sous)

	// La remontee part du repertoire courant : le chemin rendu suit sa forme
	// resolue, pas forcement celle du dossier temporaire.
	regPath, ok := perimeter.Find(".")
	if !ok {
		t.Fatal("le registre du depot devait etre trouve en remontant")
	}
	ecarte(t, corpusDir, "remontee", regPath)
}

func TestSansRegistreAmbiantAucuneNote(t *testing.T) {
	corpusDir := isole(t)

	_, reg, warnings, err := Resolve(corpusDir, "")
	if err != nil {
		t.Fatalf("resolution : %v", err)
	}
	if reg != nil || len(warnings) != 0 {
		t.Errorf("ni registre ni note attendus, obtenu %v / %v", reg, warnings)
	}
}

func TestUnPerimeterCasseResteSignale(t *testing.T) {
	corpusDir := isole(t)
	absent := filepath.Join(t.TempDir(), "nexiste-pas.yml")
	t.Setenv(perimeter.EnvVar, absent)

	ecarte(t, corpusDir, perimeter.EnvVar+" est definie", "--perimeter "+absent)
}
