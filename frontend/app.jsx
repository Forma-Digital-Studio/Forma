/* Tweaks island — applies MD3 theme + accent to <html> and persists via useTweaks. */
const TWEAK_DEFAULTS = /*EDITMODE-BEGIN*/{
  "theme": "light",
  "accent": "red",
  "font": "gsf-round"
}/*EDITMODE-END*/;

const ACCENTS = [
  { id: "red",    label: "Красный",   light: "#B3261E", dark: "#FFB4AB" },
  { id: "purple", label: "Фиолетовый", light: "#6750A4", dark: "#D0BCFF" },
  { id: "green",  label: "Зелёный",   light: "#1F6E43", dark: "#7DDDA0" },
  { id: "teal",   label: "Бирюзовый", light: "#1A6C7E", dark: "#80D8EC" },
  { id: "amber",  label: "Янтарный",  light: "#7A5900", dark: "#F2C94C" },
  { id: "pink",   label: "Розовый",   light: "#A23B72", dark: "#FFB1C8" },
];

// preview renders a Cyrillic sample in the option's own stack, so what you
// see is exactly how Russian text will render (incl. the rounded fallback)
const FONTS = [
  { id: "gsf-round", label: "Google Sans Flex + Nunito", note: "округлый · M3", css: '"Google Sans Flex","Nunito",sans-serif', vs: '"ROND" 100' },
  { id: "rubik",     label: "Rubik",     note: "округлый", css: '"Rubik",sans-serif', vs: 'normal' },
  { id: "manrope",   label: "Manrope",   note: "нейтральный", css: '"Manrope",sans-serif', vs: 'normal' },
  { id: "roboto",    label: "Roboto Flex", note: "нейтральный", css: '"Roboto Flex",sans-serif', vs: 'normal' },
  { id: "comfortaa", label: "Comfortaa", note: "мягкий", css: '"Comfortaa",sans-serif', vs: 'normal' },
];

// theme is owned by window.Theme (shared with the in-bar toggle); this only
// handles accent + font.
function applyTokens(accent, font) {
  const el = document.documentElement;
  el.setAttribute("data-accent", accent);
  if (font) el.setAttribute("data-font", font);
}
const getTheme = () => (window.Theme ? window.Theme.get() : "light");
const setTheme = (v) => { window.Theme ? window.Theme.set(v) : document.documentElement.setAttribute("data-theme", v); };

function TweaksApp() {
  const [t, setTweak] = useTweaks(TWEAK_DEFAULTS);
  const [theme, setThemeState] = React.useState(getTheme);

  React.useEffect(() => { applyTokens(t.accent, t.font); }, [t.accent, t.font]);
  // keep the radio in sync when the theme is toggled from the in-bar button
  React.useEffect(() => {
    const h = (e) => setThemeState(e.detail);
    window.addEventListener("themechange", h);
    setThemeState(getTheme());
    return () => window.removeEventListener("themechange", h);
  }, []);

  const dark = theme === "dark";
  const swatch = (a) => (dark ? a.dark : a.light);

  return (
    <TweaksPanel>
      <TweakSection label="Тема" />
      <TweakRadio
        label="Режим"
        value={theme}
        options={[{ value: "light", label: "Светлая" }, { value: "dark", label: "Тёмная" }]}
        onChange={(v) => { setTheme(v); setThemeState(v); setTweak("theme", v); }}
      />

      <TweakSection label="Акцентный цвет" />
      <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 8, padding: "2px 0" }}>
        {ACCENTS.map((a) => {
          const on = t.accent === a.id;
          return (
            <button
              key={a.id}
              onClick={() => setTweak("accent", a.id)}
              title={a.label}
              style={{
                display: "flex", flexDirection: "column", alignItems: "center", gap: 6,
                padding: "10px 6px", cursor: "pointer",
                borderRadius: 16, font: "inherit", fontSize: 11, fontWeight: 600,
                color: on ? "#fff" : "rgba(255,255,255,.66)",
                background: on ? "rgba(255,255,255,.12)" : "transparent",
                border: on ? "1px solid rgba(255,255,255,.28)" : "1px solid transparent",
                transition: "all .2s cubic-bezier(.2,0,0,1)",
              }}
            >
              <span style={{
                width: 30, height: 30, borderRadius: on ? 10 : 999,
                background: swatch(a),
                boxShadow: on ? "0 0 0 2px rgba(255,255,255,.5)" : "none",
                transition: "border-radius .3s cubic-bezier(.34,1.56,.64,1)",
              }} />
              {a.label}
            </button>
          );
        })}
      </div>

      <TweakSection label="Шрифт" />
      <div style={{ display: "grid", gap: 6, padding: "2px 0" }}>
        {FONTS.map((f) => {
          const on = t.font === f.id;
          return (
            <button
              key={f.id}
              onClick={() => setTweak("font", f.id)}
              style={{
                display: "flex", alignItems: "center", justifyContent: "space-between", gap: 10,
                padding: "9px 12px", cursor: "pointer", textAlign: "left",
                borderRadius: 14, font: "inherit",
                color: on ? "#fff" : "rgba(255,255,255,.7)",
                background: on ? "rgba(255,255,255,.12)" : "transparent",
                border: on ? "1px solid rgba(255,255,255,.28)" : "1px solid rgba(255,255,255,.10)",
                transition: "all .2s cubic-bezier(.2,0,0,1)",
              }}
            >
              <span style={{ display: "flex", flexDirection: "column", gap: 1 }}>
                <span style={{ fontFamily: f.css, fontVariationSettings: f.vs, fontSize: 18, fontWeight: 700, lineHeight: 1.1 }}>Контур</span>
                <span style={{ fontSize: 10.5, opacity: .6 }}>{f.label}</span>
              </span>
              <span style={{ fontSize: 10.5, opacity: .65, whiteSpace: "nowrap" }}>{f.note}</span>
            </button>
          );
        })}
      </div>
    </TweaksPanel>
  );
}

// Apply default tokens immediately, before the panel mounts, so the page
// renders themed even when Tweaks is closed. The host rewrites the EDITMODE
// block on save, so TWEAK_DEFAULTS already reflects the user's last choice.
applyTokens(TWEAK_DEFAULTS.accent || "red", TWEAK_DEFAULTS.font || "gsf-round");

ReactDOM.createRoot(document.getElementById("tweaks-root")).render(<TweaksApp />);
