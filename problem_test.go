package mathcaptcha

import (
	"encoding/xml"
	"math/rand"
	"strings"
	"testing"
)

func TestTemplateCount(t *testing.T) {
	if len(problemTemplates) != TemplateCount {
		t.Fatalf("TemplateCount = %d, but len(problemTemplates) = %d", TemplateCount, len(problemTemplates))
	}
}

func TestEveryTemplateRendersValidProblem(t *testing.T) {
	for index, template := range problemTemplates {
		rng := rand.New(rand.NewSource(int64(index + 1)))
		for round := 0; round < 8; round++ {
			problem := template(rng)
			if problem.Answer < -10_000_000 || problem.Answer > 10_000_000 {
				t.Fatalf("template %d produced out-of-range answer: %d", index, problem.Answer)
			}
			assertValidSVG(t, problem.SVG)
			if !strings.Contains(problem.SVG, "?") {
				t.Fatalf("template %d: problem must include a '?' prompt", index)
			}
		}
	}
}

func TestGenerateProblemWithNilRNG(t *testing.T) {
	problem := GenerateProblem(nil)
	assertValidSVG(t, problem.SVG)
	if !strings.Contains(problem.SVG, "?") {
		t.Fatal("generated problem must include a '?' prompt")
	}
}

func TestMathHelpers(t *testing.T) {
	if got := modPow(5, 261, 17); got != 14 {
		t.Fatalf("modPow(5,261,17) want 14, got %d", got)
	}
	if got := binomial(10, 3); got != 120 {
		t.Fatalf("binomial(10,3) want 120, got %d", got)
	}
	if factorial(6) != 720 || sigmaPrimePower(2, 3) != 15 {
		t.Fatalf("factorial/sigma helpers wrong: %d", factorial(6))
	}
	if got := determinant3([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 10}}); got != -3 {
		t.Fatalf("determinant3 want -3, got %d", got)
	}
	if got := determinant([][]int{{2, 0, 0, 0}, {0, 3, 0, 0}, {0, 0, 4, 0}, {0, 0, 0, 5}}); got != 120 {
		t.Fatalf("determinant4 want 120, got %d", got)
	}
	if got := superDigits(2024); got != "²⁰²⁴" {
		t.Fatalf("superDigits wrong: %q", got)
	}
	if coefVar(1, "x²") != "x²" || coefVar(3, "x²") != "3x²" {
		t.Fatal("coefVar should hide coefficient 1")
	}
}

func assertValidSVG(t *testing.T, svg string) {
	t.Helper()
	if !strings.HasPrefix(svg, "<svg ") || !strings.Contains(svg, "</svg>") {
		t.Fatalf("SVG wrapper is incomplete")
	}
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		_, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" {
				return
			}
			t.Fatalf("generated SVG is not valid XML: %v", err)
		}
	}
}
