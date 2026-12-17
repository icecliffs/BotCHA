// Package mathcaptcha generates one-time math captcha challenges rendered as
// standalone SVG images.
//
// It contains no web-framework or database dependency. Use GenerateProblem for
// a single problem, or Service for a ready-to-use in-memory challenge store
// with one-time verification, expiration and bounded memory use.
//
// A Service never exposes the expected answer in Challenge. Embed the SVG (or
// its data URI) in a login form, then call Verify with the challenge ID and the
// user's integer answer. Every Verify attempt consumes the ID; issue a fresh
// challenge after either a correct or incorrect answer.
package mathcaptcha
