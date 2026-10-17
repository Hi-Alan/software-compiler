package tir

// i18n carriers (RFC-0007 §11, S6b-B). The TIR carries the i18n STRUCTURE —
// the declared language list, the source language, and the closed set of
// derived keys with their source text. It carries no target spelling: the tag
// shape (zh_CN vs zh-CN) is the target's choice, and the locale tags here are
// the ones the BIR declared verbatim (§11.3). The translated corpus is an
// input, not an IR fact, and reaches the renderer through the same side
// channel as the wire contract and the action contracts (Renderer.SetI18N),
// so an IR golden never carries translations.

// i18n key groups (RFC-0007 §11.8): the laravel target's group closed set is
// derived from the key's top-level coordinate. `app` is #1; `entities` is
// #2–#5; `views` is #6–#7; `menu` is #9. `ui` / `errors` belong to the
// target's own chrome and therefore never appear here (§11.1 row 12).
const (
	I18NGroupApp      = "app"
	I18NGroupEntities = "entities"
	I18NGroupViews    = "views"
	I18NGroupMenu     = "menu"
)

// I18N is the target-independent i18n structure of one compile.
type I18N struct {
	// Source is the source (and fallback) language: BIR locales[0].
	Source string `yaml:"source"`
	// Locales is the declared language list in declaration order.
	Locales []string `yaml:"locales"`
	// Keys is the closed set of derived keys (RFC-0007 §11.1 #1–#7, #9),
	// each with the source text the BIR / PS already carries. #8, #10, #11
	// have no stable coordinate and are not produced (D6, D7); #12 (chrome)
	// belongs to the target.
	Keys []I18NKey `yaml:"keys"`
}

// I18NKey is one derived key.
type I18NKey struct {
	Key string `yaml:"key"`
	// Group is the laravel group this key belongs to (see the constants).
	Group string `yaml:"group"`
	// Source is the source-language text the key resolves to. It is the
	// single authority for source text (§11.4): a corpus file for the source
	// language is I18N-004, so this value never comes from the corpus.
	Source string `yaml:"source"`
}
