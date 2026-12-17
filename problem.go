package mathcaptcha

import (
	"fmt"
	mathrand "math/rand"
	"strconv"
	"strings"
)

// Problem is one generated math captcha problem. Answer is the expected
// integer solution and must only be kept on the server. SVG is a standalone
// <svg> document that can be embedded in an HTML page or encoded as a data URI.
type Problem struct {
	Answer int
	SVG    string
}

// TemplateCount is the number of built-in problem templates.
const TemplateCount = 36

// problemTemplates lists the built-in problem generators in stable order.
var problemTemplates = []func(*mathrand.Rand) Problem{
	nestedIntegralProblem,
	hardLimitProblem,
	seriesProblem,
	partialDerivativeProblem,
	matrixPolynomialProblem,
	doubleIntegralProblem,
	gammaIntegralProblem,
	eulerPhiProblem,
	modularPowerProblem,
	catalanProblem,
	fibonacciProblem,
	determinant3Problem,
	vectorTripleProductProblem,
	poissonMomentProblem,
	generatingCoefficientProblem,
	sigmaDivisorProblem,
	tripleIntegralProblem,
	chainRuleProblem,
	rationalLimitInfinityProblem,
	improperIntegralProblem,
	eigenSquareSumProblem,
	matrixExpressionProblem,
	lcmProblem,
	modularInverseProblem,
	cubicSumProblem,
	binomialModProblem,
	binomialMomentProblem,
	linearRecurrenceProblem,
	linearRecurrence2Problem,
	vietaProblem,
	symmetricSystemProblem,
	complexModulusProblem,
	triangleAreaProblem,
	tetrahedronVolumeProblem,
	determinant4Problem,
	crtProblem,
}

// GenerateProblem generates a random problem and its SVG image. Pass nil to
// use a fresh seed derived from crypto/rand; pass a caller-owned RNG for
// deterministic tests. A *rand.Rand is not safe for concurrent use.
func GenerateProblem(rng *mathrand.Rand) Problem {
	if rng == nil {
		rng = NewRNG()
	}
	return problemTemplates[rng.Intn(len(problemTemplates))](rng)
}

// 高等数学题目模板：题目本身是一道高数 / 线性代数 / 概率论 / 数论题，答案是它的整数解。
// 嵌套定积分：∫_0^1 x² (∫_0^x (10k t + 40k t⁴) dt) dx
// = ∫_0^1 (5k x⁴ + 8k x⁷) dx = k + k = 2k
func nestedIntegralProblem(r *mathrand.Rand) Problem {
	k := 1 + r.Intn(5)
	answer := 2 * k
	integrand := fmt.Sprintf("(%dt + %dt⁴)", 10*k, 40*k)
	body := svgText(14, 68, 18, "", fmt.Sprintf("∫₀¹ x² (∫₀ˣ %s dt) dx = ?", integrand))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 难看的极限：lim(x→0) [tan(ax) - sin(bx) + ln(1+cx²)] / x = a - b
func hardLimitProblem(r *mathrand.Rand) Problem {
	a := 3 + r.Intn(3)
	b := 1 + r.Intn(2)
	c := 1 + r.Intn(3)
	answer := a - b
	logTerm := "x²"
	if c != 1 {
		logTerm = fmt.Sprintf("%dx²", c)
	}
	numerator := fmt.Sprintf("tan(%dx) - sin(%dx) + ln(1+%s)", a, b, logTerm)
	body := svgText(10, 64, 26, "", "lim") +
		svgText(14, 90, 13, "", "x→0") +
		svgText(196, 42, 17, "middle", numerator) +
		`<line x1="92" y1="54" x2="300" y2="54" stroke="#101828" stroke-width="1.6"/>` +
		svgText(196, 84, 22, "middle", "x") +
		svgText(308, 66, 20, "", "= ?")
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 级数求和：Σ_{n=1}^{∞} (a n + b) / c^n = (a c + b(c-1)) / (c-1)²
func seriesProblem(r *mathrand.Rand) Problem {
	base := 2 + r.Intn(3)
	var a, b int
	switch base {
	case 2:
		a = 1 + r.Intn(3)
		b = 1 + r.Intn(3)
	case 3:
		a = 4 * (1 + r.Intn(2))
		b = 2 * (1 + r.Intn(2))
	default:
		a = 9 * (1 + r.Intn(2))
		b = 3 * (1 + r.Intn(2))
	}
	answer := (a*base + b*(base-1)) / ((base - 1) * (base - 1))
	term := fmt.Sprintf("%dn", a)
	if a == 1 {
		term = "n"
	}
	numerator := fmt.Sprintf("(%s + %d)", term, b)
	denominator := fmt.Sprintf(`%d<tspan dy="-9" font-size="14">n</tspan><tspan dy="9"> </tspan>`, base)
	body := svgText(24, 74, 44, "", "Σ") +
		svgText(46, 34, 16, "", "∞") +
		svgText(40, 97, 12, "", "n=1") +
		svgText(196, 44, 21, "middle", numerator) +
		`<line x1="138" y1="56" x2="254" y2="56" stroke="#101828" stroke-width="1.6"/>` +
		svgText(196, 86, 21, "middle", denominator) +
		svgText(268, 66, 21, "", "= ?")
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 二阶混合偏导：f = a x²y + b xy² + c xy³，
// ∂²f/∂x∂y|_{(1,1)} = 2a + 2b + 3c
func partialDerivativeProblem(r *mathrand.Rand) Problem {
	a := 1 + r.Intn(3)
	b := 1 + r.Intn(3)
	c := 1 + r.Intn(3)
	answer := 2*a + 2*b + 3*c
	term := func(coef int, expr string) string {
		if coef == 1 {
			return expr
		}
		return strconv.Itoa(coef) + expr
	}
	line1 := fmt.Sprintf("f(x, y) = %s + %s + %s", term(a, "x²y"), term(b, "xy²"), term(c, "xy³"))
	line2 := `∂²f/∂x∂y|<tspan dy="4" font-size="13">(1,1)</tspan><tspan dy="-4"> = ?</tspan>`
	body := svgText(16, 44, 21, "", line1) + svgText(16, 88, 21, "", line2)
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 矩阵多项式：A 为 2x2 整数矩阵，求 det(A² + kI)
func matrixPolynomialProblem(r *mathrand.Rand) Problem {
	a, b := r.Intn(5)-2, r.Intn(5)-2
	c, d := r.Intn(5)-2, r.Intn(5)-2
	k := 1 + r.Intn(3)
	rows := [][]int{{a, b}, {c, d}}
	m11 := a*a + b*c + k
	m12 := b * (a + d)
	m21 := c * (a + d)
	m22 := d*d + b*c + k
	answer := m11*m22 - m12*m21
	label := "det(A² + I) = ?"
	if k != 1 {
		label = fmt.Sprintf("det(A² + %dI) = ?", k)
	}
	body := svgText(14, 66, 21, "", "A =") +
		matrixSVG(rows) +
		svgText(214, 66, 18, "", label)
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 二重积分：∫_0^1∫_0^1 (3p x² + 3q y² + 4r xy) dy dx = p + q + r
func doubleIntegralProblem(r *mathrand.Rand) Problem {
	p := 1 + r.Intn(3)
	q := 1 + r.Intn(3)
	rr := 1 + r.Intn(3)
	answer := p + q + rr
	integrand := fmt.Sprintf("(%dx² + %dy² + %dxy) dy dx = ?", 3*p, 3*q, 4*rr)
	body := svgText(12, 70, 26, "", "∫₀¹∫₀¹") +
		svgText(94, 70, 18, "", integrand)
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 反常积分（Gamma 函数）：∫_0^∞ x^(2n) e^(-x) dx = (2n)!
func gammaIntegralProblem(r *mathrand.Rand) Problem {
	n := 1 + r.Intn(4)
	answer := factorial(2 * n)
	body := svgText(16, 68, 22, "", fmt.Sprintf("∫₀∞ %s%s dx = ?", sup("x", strconv.Itoa(2*n)), sup("e", "-x")))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 数论：欧拉函数 φ(2^a · 3^b · 5^c)
func eulerPhiProblem(r *mathrand.Rand) Problem {
	a, b, c := 1+r.Intn(3), 1+r.Intn(3), 1+r.Intn(3)
	answer := powInt(2, a-1) * (2 * powInt(3, b-1)) * (4 * powInt(5, c-1))
	body := svgText(16, 68, 22, "", fmt.Sprintf("φ(2%s·3%s·5%s) = ?", superDigits(a), superDigits(b), superDigits(c)))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 数论：模意义下的快速幂 a^e mod m
func modularPowerProblem(r *mathrand.Rand) Problem {
	base := 2 + r.Intn(7)
	mods := []int{7, 11, 13, 17, 19}
	mod := mods[r.Intn(len(mods))]
	exp := 50 + r.Intn(451)
	answer := modPow(base, exp, mod)
	body := svgText(18, 68, 23, "", fmt.Sprintf("%d%s mod %d = ?", base, superDigits(exp), mod))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 计数：Catalan 数 (2n)! / ((n+1)·(n!)²)
func catalanProblem(r *mathrand.Rand) Problem {
	n := 3 + r.Intn(5)
	answer := binomial(2*n, n) / (n + 1)
	body := svgText(170, 42, 20, "middle", fmt.Sprintf("%d!", 2*n)) +
		`<line x1="120" y1="53" x2="230" y2="53" stroke="#101828" stroke-width="1.6"/>` +
		svgText(170, 86, 18, "middle", fmt.Sprintf("(%d)·(%d!)%s", n+1, n, superDigits(2))) +
		svgText(248, 68, 21, "", "= ?")
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 递推：a(n)=a(n-1)+a(n-2)，a(0)=0，a(1)=1
func fibonacciProblem(r *mathrand.Rand) Problem {
	n := 8 + r.Intn(13)
	a, b := 0, 1
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	body := svgText(12, 42, 15, "", "a(n)=a(n-1)+a(n-2), a(0)=0, a(1)=1") +
		svgText(14, 86, 22, "", fmt.Sprintf("a(%d) = ?", n))
	return Problem{Answer: a, SVG: renderMathSVG(r, body)}
}

// 线性代数：3x3 行列式
func determinant3Problem(r *mathrand.Rand) Problem {
	rows := make([][]int, 3)
	for i := 0; i < 3; i++ {
		rows[i] = make([]int, 3)
		for j := 0; j < 3; j++ {
			rows[i][j] = r.Intn(7) - 3
		}
	}
	body := svgText(14, 66, 21, "", "A =") +
		matrixSVG(rows) +
		svgText(214, 66, 19, "", "det(A) = ?")
	return Problem{Answer: determinant3(rows), SVG: renderMathSVG(r, body)}
}

// 向量代数：标量三重积 (a × b) · c
func vectorTripleProductProblem(r *mathrand.Rand) Problem {
	a := [3]int{r.Intn(7) - 3, r.Intn(7) - 3, r.Intn(7) - 3}
	b := [3]int{r.Intn(7) - 3, r.Intn(7) - 3, r.Intn(7) - 3}
	c := [3]int{r.Intn(7) - 3, r.Intn(7) - 3, r.Intn(7) - 3}
	answer := determinant3([][]int{a[:], b[:], c[:]})
	line1 := fmt.Sprintf(
		"a=(%d,%d,%d), b=(%d,%d,%d), c=(%d,%d,%d)",
		a[0], a[1], a[2], b[0], b[1], b[2], c[0], c[1], c[2],
	)
	body := svgText(12, 42, 15, "", line1) +
		svgText(12, 86, 22, "", "(a × b) · c = ?")
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 概率论：X ~ Poisson(λ)，E[X³] = λ³ + 3λ² + λ
func poissonMomentProblem(r *mathrand.Rand) Problem {
	lambda := 2 + r.Intn(5)
	answer := lambda*lambda*lambda + 3*lambda*lambda + lambda
	body := svgText(14, 68, 21, "", fmt.Sprintf("X∼Pois(%d), E[X³] = ?", lambda))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 生成函数：求 (1+x+x²)^n 中 x^k 的系数
func generatingCoefficientProblem(r *mathrand.Rand) Problem {
	n := 2 + r.Intn(3)
	k := 1 + r.Intn(2*n)
	dp := make([]int, 2*n+1)
	dp[0] = 1
	for i := 0; i < n; i++ {
		next := make([]int, 2*n+1)
		for j := 0; j <= 2*n; j++ {
			if dp[j] == 0 {
				continue
			}
			for add := 0; add <= 2 && j+add <= 2*n; add++ {
				next[j+add] += dp[j]
			}
		}
		dp = next
	}
	body := svgText(14, 68, 21, "", fmt.Sprintf("[x%s](1+x+x²)%s = ?", superDigits(k), superDigits(n)))
	return Problem{Answer: dp[k], SVG: renderMathSVG(r, body)}
}

// 数论：约数和 σ(2^a · 3^b · 5^c)
func sigmaDivisorProblem(r *mathrand.Rand) Problem {
	a, b, c := 1+r.Intn(2), 1+r.Intn(2), 1+r.Intn(2)
	answer := sigmaPrimePower(2, a) * sigmaPrimePower(3, b) * sigmaPrimePower(5, c)
	body := svgText(14, 68, 21, "", fmt.Sprintf("σ(2%s·3%s·5%s) = ?", superDigits(a), superDigits(b), superDigits(c)))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 三重积分：∫_0^1∫_0^1∫_0^1 (2px + 2qy + 2rz) dz dy dx = p + q + r
func tripleIntegralProblem(r *mathrand.Rand) Problem {
	p, q, s := 1+r.Intn(3), 1+r.Intn(3), 1+r.Intn(3)
	answer := p + q + s
	body := svgText(8, 68, 16, "", fmt.Sprintf("∫₀¹∫₀¹∫₀¹ (%dx + %dy + %dz) dz dy dx = ?", 2*p, 2*q, 2*s))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 链式法则：d/dx[(a x² + b)^n]|_{x=1} = 2a n (a+b)^(n-1)
func chainRuleProblem(r *mathrand.Rand) Problem {
	a := 1 + r.Intn(3)
	b := 1 + r.Intn(3)
	n := 2 + r.Intn(3)
	answer := 2 * a * n * powInt(a+b, n-1)
	body := svgText(12, 68, 19, "", fmt.Sprintf("d/dx[(%s + %d)%s]|_{x=1} = ?", coefVar(a, "x²"), b, superDigits(n)))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 无穷极限有理分式：lim(x→∞)(k·d x³ + ...)/(d x³ + ...) = k
func rationalLimitInfinityProblem(r *mathrand.Rand) Problem {
	k := 2 + r.Intn(4)
	den := 1 + r.Intn(3)
	num := k * den
	numPoly := polynomial3(num, r.Intn(9), r.Intn(9), r.Intn(9))
	denPoly := polynomial3(den, r.Intn(9), r.Intn(9), r.Intn(9))
	body := svgText(8, 64, 23, "", "lim") +
		svgText(12, 88, 12, "", "x→∞") +
		svgText(196, 42, 14, "middle", numPoly) +
		`<line x1="96" y1="52" x2="296" y2="52" stroke="#101828" stroke-width="1.6"/>` +
		svgText(196, 78, 14, "middle", denPoly) +
		svgText(300, 64, 18, "", "= ?")
	return Problem{Answer: k, SVG: renderMathSVG(r, body)}
}

// 反常积分：∫_1^∞ (coef/x^p) dx = coef/(p-1) = k
func improperIntegralProblem(r *mathrand.Rand) Problem {
	k := 2 + r.Intn(8)
	p := 2 + r.Intn(2)
	coef := k * (p - 1)
	body := svgText(14, 68, 21, "", fmt.Sprintf("∫₁∞ (%d/x%s) dx = ?", coef, superDigits(p)))
	return Problem{Answer: k, SVG: renderMathSVG(r, body)}
}

// 线性代数：二阶矩阵 A 满足 λ₁² + λ₂² = (tr A)² - 2 det A
func eigenSquareSumProblem(r *mathrand.Rand) Problem {
	a, b := r.Intn(7)-3, r.Intn(7)-3
	c, d := r.Intn(7)-3, r.Intn(7)-3
	rows := [][]int{{a, b}, {c, d}}
	tr := a + d
	det := a*d - b*c
	answer := tr*tr - 2*det
	body := svgText(14, 66, 21, "", "A =") +
		matrixSVG(rows) +
		svgText(214, 66, 18, "", "λ₁² + λ₂² = ?")
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 矩阵多项式：2x2 矩阵 A，求 det(A³ + kI)
func matrixExpressionProblem(r *mathrand.Rand) Problem {
	a, b := r.Intn(5)-2, r.Intn(5)-2
	c, d := r.Intn(5)-2, r.Intn(5)-2
	k := 1 + r.Intn(3)
	rows := [][]int{{a, b}, {c, d}}
	a2, b2 := a*a+b*c, b*(a+d)
	c2, d2 := c*(a+d), d*d+b*c
	a3 := a2*a + b2*c
	b3 := a2*b + b2*d
	c3 := c2*a + d2*c
	d3 := c2*b + d2*d
	answer := (a3+k)*(d3+k) - b3*c3
	label := "det(A³ + I) = ?"
	if k != 1 {
		label = fmt.Sprintf("det(A³ + %dI) = ?", k)
	}
	body := svgText(14, 66, 20, "", "A =") +
		matrixSVG(rows) +
		svgText(212, 66, 17, "", label)
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 数论：lcm(2^a·3^b, 3^c·5^d)
func lcmProblem(r *mathrand.Rand) Problem {
	a, b, c, d := 1+r.Intn(3), 1+r.Intn(3), 1+r.Intn(3), 1+r.Intn(3)
	maxBC := b
	if c > maxBC {
		maxBC = c
	}
	answer := powInt(2, a) * powInt(3, maxBC) * powInt(5, d)
	body := svgText(14, 68, 20, "", fmt.Sprintf(
		"lcm(2%s·3%s, 3%s·5%s) = ?",
		superDigits(a), superDigits(b), superDigits(c), superDigits(d),
	))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 数论：模逆元 a⁻¹ mod p
func modularInverseProblem(r *mathrand.Rand) Problem {
	primes := []int{11, 13, 17, 19, 23}
	p := primes[r.Intn(len(primes))]
	a := 2 + r.Intn(p-2)
	inv := 0
	for x := 1; x < p; x++ {
		if (a*x)%p == 1 {
			inv = x
			break
		}
	}
	body := svgText(18, 68, 22, "", fmt.Sprintf("%d%s mod %d = ?", a, superDigits(-1), p))
	return Problem{Answer: inv, SVG: renderMathSVG(r, body)}
}

// 有限和：Σ_{k=1}^n k³ = (n(n+1)/2)²
func cubicSumProblem(r *mathrand.Rand) Problem {
	n := 4 + r.Intn(9)
	t := n * (n + 1) / 2
	answer := t * t
	body := svgText(24, 74, 42, "", "Σ") +
		svgText(44, 34, 16, "", strconv.Itoa(n)) +
		svgText(32, 97, 12, "", "k=1") +
		svgText(82, 68, 24, "", "k³ = ?")
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 组合数取模：C(n,k) mod p
func binomialModProblem(r *mathrand.Rand) Problem {
	primes := []int{7, 11, 13}
	p := primes[r.Intn(len(primes))]
	n := 20 + r.Intn(21)
	k := 5 + r.Intn(11)
	if k > n {
		k = n / 2
	}
	row := make([]int, k+1)
	row[0] = 1
	for i := 1; i <= n; i++ {
		for j := k; j >= 1; j-- {
			if j <= i {
				row[j] = (row[j] + row[j-1]) % p
			}
		}
	}
	body := svgText(16, 68, 21, "", fmt.Sprintf("C(%d, %d) mod %d = ?", n, k, p))
	return Problem{Answer: row[k], SVG: renderMathSVG(r, body)}
}

// 概率：X~Bin(n, 1/2)，E[X²] = (n+n²)/4
func binomialMomentProblem(r *mathrand.Rand) Problem {
	n := 4 * (1 + r.Intn(5))
	answer := (n + n*n) / 4
	body := svgText(14, 68, 21, "", fmt.Sprintf("X∼Bin(%d, 1/2), E[X²] = ?", n))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 递推：a(n+1)=p·a(n)+q
func linearRecurrenceProblem(r *mathrand.Rand) Problem {
	p := 2 + r.Intn(2)
	q := 1 + r.Intn(3)
	a0 := 1 + r.Intn(4)
	n := 4 + r.Intn(5)
	val := a0
	for i := 0; i < n; i++ {
		val = p*val + q
	}
	line1 := fmt.Sprintf("a(n+1)=%d·a(n)+%d, a(0)=%d", p, q, a0)
	body := svgText(14, 42, 15, "", line1) +
		svgText(14, 86, 22, "", fmt.Sprintf("a(%d) = ?", n))
	return Problem{Answer: val, SVG: renderMathSVG(r, body)}
}

// 二阶递推：a(n)=p·a(n-1)+q·a(n-2)
func linearRecurrence2Problem(r *mathrand.Rand) Problem {
	p := 1 + r.Intn(2)
	q := 1 + r.Intn(2)
	a0 := r.Intn(3)
	a1 := 1 + r.Intn(3)
	n := 6 + r.Intn(5)
	prev, cur := a0, a1
	for i := 2; i <= n; i++ {
		prev, cur = cur, p*cur+q*prev
	}
	line1 := fmt.Sprintf("a(n)=%s+%s, a(0)=%d, a(1)=%d", coefVar(p, "a(n-1)"), coefVar(q, "a(n-2)"), a0, a1)
	body := svgText(10, 42, 13, "", line1) +
		svgText(12, 86, 22, "", fmt.Sprintf("a(%d) = ?", n))
	return Problem{Answer: cur, SVG: renderMathSVG(r, body)}
}

// 代数：三次方程 x³ - px² + qx - r = 0，求 r₁² + r₂² + r₃² = p² - 2q
func vietaProblem(r *mathrand.Rand) Problem {
	p := 2 + r.Intn(5)
	q := 1 + r.Intn(6)
	rr := 1 + r.Intn(5)
	answer := p*p - 2*q
	coef := func(v int) string {
		if v == 1 {
			return ""
		}
		return strconv.Itoa(v)
	}
	poly := fmt.Sprintf("x³ - %sx² + %sx - %d = 0", coef(p), coef(q), rr)
	body := svgText(16, 42, 21, "", poly) +
		svgText(16, 86, 21, "", "r₁² + r₂² + r₃² = ?")
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 对称式：x+y+z=s, xy+yz+zx=q, xyz=r，求 x²+y²+z² = s² - 2q
func symmetricSystemProblem(r *mathrand.Rand) Problem {
	s := 3 + r.Intn(6)
	q := 1 + r.Intn(8)
	rr := 1 + r.Intn(5)
	answer := s*s - 2*q
	line1 := fmt.Sprintf("x+y+z=%d, xy+yz+zx=%d, xyz=%d", s, q, rr)
	body := svgText(12, 44, 17, "", line1) +
		svgText(12, 86, 21, "", "x² + y² + z² = ?")
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 复数模：|(a ± bi)^n| = (a²+b²)^(n/2)
func complexModulusProblem(r *mathrand.Rand) Problem {
	a := 1 + r.Intn(3)
	b := 1 + r.Intn(3)
	order := 2 * (1 + r.Intn(4))
	answer := powInt(a*a+b*b, order/2)
	sign := "+"
	if r.Intn(2) == 1 {
		sign = "-"
	}
	imag := "i"
	if b != 1 {
		imag = fmt.Sprintf("%di", b)
	}
	expr := fmt.Sprintf("|(%d%s%s)%s| = ?", a, sign, imag, superDigits(order))
	body := svgText(16, 68, 22, "", expr)
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

// 解析几何：三点围成三角形面积（坐标随机，保证面积为整数）
func triangleAreaProblem(r *mathrand.Rand) Problem {
	for {
		x1, y1 := r.Intn(9)-4, r.Intn(9)-4
		x2, y2 := r.Intn(9)-4, r.Intn(9)-4
		x3, y3 := r.Intn(9)-4, r.Intn(9)-4
		cross := (x2-x1)*(y3-y1) - (x3-x1)*(y2-y1)
		if cross == 0 || cross%2 != 0 {
			continue
		}
		if cross < 0 {
			cross = -cross
		}
		line1 := fmt.Sprintf("A(%d,%d), B(%d,%d), C(%d,%d)", x1, y1, x2, y2, x3, y3)
		body := svgText(12, 42, 16, "", line1) +
			svgText(12, 86, 21, "", "S△ABC = ?")
		return Problem{Answer: cross / 2, SVG: renderMathSVG(r, body)}
	}
}

// 立体几何：四面体体积 = |det|/6
func tetrahedronVolumeProblem(r *mathrand.Rand) Problem {
	point := func() [3]int {
		return [3]int{r.Intn(5) - 2, r.Intn(5) - 2, r.Intn(5) - 2}
	}
	for {
		a, b, c, d := point(), point(), point(), point()
		rows := [][]int{
			{b[0] - a[0], b[1] - a[1], b[2] - a[2]},
			{c[0] - a[0], c[1] - a[1], c[2] - a[2]},
			{d[0] - a[0], d[1] - a[1], d[2] - a[2]},
		}
		det := determinant3(rows)
		if det == 0 || det%6 != 0 {
			continue
		}
		if det < 0 {
			det = -det
		}
		line1 := fmt.Sprintf("A(%d,%d,%d), B(%d,%d,%d)", a[0], a[1], a[2], b[0], b[1], b[2])
		line2 := fmt.Sprintf("C(%d,%d,%d), D(%d,%d,%d)", c[0], c[1], c[2], d[0], d[1], d[2])
		body := svgText(12, 34, 13, "", line1) +
			svgText(12, 56, 13, "", line2) +
			svgText(12, 88, 20, "", "V(ABCD) = ?")
		return Problem{Answer: det / 6, SVG: renderMathSVG(r, body)}
	}
}

// 线性代数：4x4 行列式
func determinant4Problem(r *mathrand.Rand) Problem {
	rows := make([][]int, 4)
	for i := 0; i < 4; i++ {
		rows[i] = make([]int, 4)
		for j := 0; j < 4; j++ {
			rows[i][j] = r.Intn(5) - 2
		}
	}
	body := svgText(14, 64, 19, "", "A =") +
		matrixSVG(rows) +
		svgText(210, 64, 16, "", "det(A) = ?")
	return Problem{Answer: determinant(rows), SVG: renderMathSVG(r, body)}
}

// 数论：中国剩余定理 x ≡ a (mod m), x ≡ b (mod n)
func crtProblem(r *mathrand.Rand) Problem {
	m := 3 + r.Intn(4)
	n := 5 + r.Intn(4)
	for gcdInt(m, n) != 1 {
		n++
	}
	a := 1 + r.Intn(m-1)
	b := 1 + r.Intn(n-1)
	answer := 0
	for x := 0; x < m*n; x++ {
		if x%m == a && x%n == b {
			answer = x
			break
		}
	}
	body := svgText(14, 42, 19, "", fmt.Sprintf("x ≡ %d (mod %d)", a, m)) +
		svgText(14, 86, 19, "", fmt.Sprintf("x ≡ %d (mod %d),  x = ?", b, n))
	return Problem{Answer: answer, SVG: renderMathSVG(r, body)}
}

func polynomial3(a, b, c, d int) string {
	var s strings.Builder
	fmt.Fprintf(&s, "%dx³", a)
	add := func(coef int, term string) {
		if coef == 0 {
			return
		}
		if coef > 0 {
			s.WriteString(" + ")
		} else {
			s.WriteString(" - ")
			coef = -coef
		}
		if coef == 1 {
			s.WriteString(term)
		} else {
			fmt.Fprintf(&s, "%d%s", coef, term)
		}
	}
	add(b, "x²")
	add(c, "x")
	if d > 0 {
		fmt.Fprintf(&s, " + %d", d)
	} else if d < 0 {
		fmt.Fprintf(&s, " - %d", -d)
	}
	return s.String()
}

func gcdInt(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func determinant(rows [][]int) int {
	n := len(rows)
	if n == 1 {
		return rows[0][0]
	}
	if n == 2 {
		return rows[0][0]*rows[1][1] - rows[0][1]*rows[1][0]
	}
	if n == 3 {
		return determinant3(rows)
	}
	total := 0
	for col := 0; col < n; col++ {
		minor := make([][]int, 0, n-1)
		for i := 1; i < n; i++ {
			row := make([]int, 0, n-1)
			for j := 0; j < n; j++ {
				if j != col {
					row = append(row, rows[i][j])
				}
			}
			minor = append(minor, row)
		}
		sign := 1
		if col%2 == 1 {
			sign = -1
		}
		total += sign * rows[0][col] * determinant(minor)
	}
	return total
}

func coefVar(coef int, expr string) string {
	if coef == 1 {
		return expr
	}
	return strconv.Itoa(coef) + expr
}

func powInt(base, exp int) int {
	out := 1
	for i := 0; i < exp; i++ {
		out *= base
	}
	return out
}

func factorial(n int) int {
	out := 1
	for i := 2; i <= n; i++ {
		out *= i
	}
	return out
}

func binomial(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	if k > n-k {
		k = n - k
	}
	out := 1
	for i := 1; i <= k; i++ {
		out = out * (n - k + i) / i
	}
	return out
}

func modPow(base, exp, mod int) int {
	out := 1
	base %= mod
	for exp > 0 {
		if exp&1 == 1 {
			out = (out * base) % mod
		}
		base = (base * base) % mod
		exp >>= 1
	}
	return out
}

func sigmaPrimePower(p, k int) int {
	return (powInt(p, k+1) - 1) / (p - 1)
}

func determinant3(rows [][]int) int {
	return rows[0][0]*(rows[1][1]*rows[2][2]-rows[1][2]*rows[2][1]) -
		rows[0][1]*(rows[1][0]*rows[2][2]-rows[1][2]*rows[2][0]) +
		rows[0][2]*(rows[1][0]*rows[2][1]-rows[1][1]*rows[2][0])
}

func superDigits(value int) string {
	digits := "⁰¹²³⁴⁵⁶⁷⁸⁹"
	raw := strconv.Itoa(value)
	if value < 0 {
		raw = strings.TrimPrefix(raw, "-")
	}
	var b strings.Builder
	if value < 0 {
		b.WriteString("⁻")
	}
	for _, ch := range raw {
		if ch >= '0' && ch <= '9' {
			b.WriteRune([]rune(digits)[int(ch-'0')])
		}
	}
	return b.String()
}

func matrixSVG(rows [][]int) string {
	n := len(rows[0])
	left := `<path d="M 74 22 L 60 22 L 60 88 L 74 88" fill="none" stroke="#101828" stroke-width="2"/>`
	right := `<path d="M 186 22 L 200 22 L 200 88 L 186 88" fill="none" stroke="#101828" stroke-width="2"/>`
	var b strings.Builder
	b.WriteString(left)
	b.WriteString(right)
	if n == 2 {
		cols := []int{98, 160}
		rowsY := []int{46, 80}
		for i := 0; i < 2; i++ {
			for j := 0; j < 2; j++ {
				b.WriteString(svgText(cols[j], rowsY[i], 24, "middle", strconv.Itoa(rows[i][j])))
			}
		}
		return b.String()
	}
	if n == 4 {
		cols := []int{80, 112, 144, 176}
		rowsY := []int{36, 54, 72, 88}
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				b.WriteString(svgText(cols[j], rowsY[i], 13, "middle", strconv.Itoa(rows[i][j])))
			}
		}
		return b.String()
	}
	cols := []int{84, 130, 176}
	rowsY := []int{36, 58, 80}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			b.WriteString(svgText(cols[j], rowsY[i], 18, "middle", strconv.Itoa(rows[i][j])))
		}
	}
	return b.String()
}

func sup(base, exponent string) string {
	return base + `<tspan dy="-9" font-size="16">` + exponent + `</tspan><tspan dy="9"> </tspan>`
}

func svgText(x, y, size int, anchor, content string) string {
	if anchor != "" {
		return fmt.Sprintf(`<text x="%d" y="%d" font-size="%d" text-anchor="%s">%s</text>`, x, y, size, anchor, content)
	}
	return fmt.Sprintf(`<text x="%d" y="%d" font-size="%d">%s</text>`, x, y, size, content)
}

func svgNoise(r *mathrand.Rand) string {
	palette := []string{"#1f3b73", "#7c3aed", "#9b2c2c", "#0f766e", "#4b5563"}
	var b strings.Builder
	for i := 0; i < 7; i++ {
		x1, y1 := r.Intn(360), r.Intn(110)
		cx, cy := r.Intn(360), r.Intn(110)
		x2, y2 := r.Intn(360), r.Intn(110)
		color := palette[r.Intn(len(palette))]
		opacity := 0.10 + r.Float64()*0.12
		fmt.Fprintf(
			&b,
			`<path d="M %d %d Q %d %d %d %d" fill="none" stroke="%s" stroke-width="%.1f" opacity="%.2f"/>`,
			x1, y1, cx, cy, x2, y2, color, 1+r.Float64(), opacity,
		)
	}
	for i := 0; i < 26; i++ {
		fmt.Fprintf(
			&b,
			`<circle cx="%d" cy="%d" r="%.1f" fill="%s" opacity="%.2f"/>`,
			r.Intn(360), r.Intn(110), 0.6+r.Float64()*1.2, palette[r.Intn(len(palette))], 0.12+r.Float64()*0.18,
		)
	}
	return b.String()
}

func renderMathSVG(r *mathrand.Rand, body string) string {
	seed := 1 + r.Intn(9973)
	angle := -2.2 + r.Float64()*4.4
	skew := -1.4 + r.Float64()*2.8
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="360" height="110" viewBox="0 0 360 110">`)
	fmt.Fprintf(
		&b,
		`<defs><filter id="w" x="-6%%" y="-6%%" width="112%%" height="112%%"><feTurbulence type="fractalNoise" baseFrequency="0.02 0.035" numOctaves="1" seed="%d" result="n"/><feDisplacementMap in="SourceGraphic" in2="n" scale="1.8" xChannelSelector="R" yChannelSelector="G"/></filter><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fbfaf4"/><stop offset="1" stop-color="#eef2f8"/></linearGradient></defs>`,
		seed,
	)
	b.WriteString(`<rect width="360" height="110" fill="url(#g)"/>`)
	b.WriteString(svgNoise(r))
	fmt.Fprintf(
		&b,
		`<g filter="url(#w)" transform="rotate(%.2f 180 55) skewX(%.2f)" font-family="'Cambria Math','STIX Two Math','DejaVu Serif','Times New Roman',serif" fill="#101828">`,
		angle, skew,
	)
	b.WriteString(body)
	b.WriteString(`</g></svg>`)
	return b.String()
}
