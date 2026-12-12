// server-soc2: code ↔ consequence split for the SOC 2 readiness worker's merged fixes.
// Measured 2026-11-11..2026-12-11 (snapshot 2026-12-11T19:20Z); refresh plan in ../refresh/server-soc2.md.
window.CracktroDeck.slide({
  id: "server-soc2",
  css: `
    .ss2 { color: #f0f6fc; }
    .ss2 header { position: absolute; top: 64px; left: 110px; width: 1700px; }
    .ss2 h2 { margin: 12px 0 14px; font: 750 58px/1.04 var(--display, var(--sans)); letter-spacing: -.03em; max-width: 1500px; }
    .ss2 .ck-kicker { color: #58a6ff; }
    .ss2 header .ck-measured { white-space: normal; max-width: 1500px; line-height: 1.5; }
    .ss2-code { position: absolute; left: 110px; top: 330px; width: 960px; height: 400px; border: 1.5px solid #30363d;
      border-radius: 14px; background: #0d1117cc; overflow: hidden; transition: opacity .45s; }
    .ss2-layer { position: absolute; inset: 0; padding: 18px 24px; opacity: 0; transform: translateY(12px);
      transition: opacity .45s, transform .45s; }
    .ss2[data-step="0"] .ss2-layer.a, .ss2[data-step="1"] .ss2-layer.a,
    .ss2[data-step="2"] .ss2-layer.b, .ss2[data-step="3"] .ss2-layer.c, .ss2[data-step="4"] .ss2-layer.c { opacity: 1; transform: none; }
    .ss2-file { display: flex; justify-content: space-between; gap: 16px; margin: 0 0 14px; padding-bottom: 10px;
      border-bottom: 1px solid #30363d; color: #c9d1d9; font: 600 18px var(--mono); }
    .ss2-file b { color: #58a6ff; font-weight: 750; }
    .ss2-ln { margin: 0; white-space: pre; color: #8b949e; font: 500 18px/1.55 var(--mono); transition: opacity .45s, color .45s; }
    .ss2-ln.del { color: #f0f6fc; }
    .ss2-ln.del::before { content: "- "; color: #8b949e; }
    .ss2-ln.add { color: #cae8ff; }
    .ss2-ln.add::before { content: "+ "; color: #58a6ff; }
    .ss2-ln.ctx::before, .ss2-ln.cm::before { content: "  "; }
    .ss2-ln.cm { color: #6e7681; font-style: italic; }
    .ss2-layer.a .ss2-ln.add, .ss2-layer.a .ss2-ln.cm { opacity: 0; }
    .ss2[data-step="1"] .ss2-layer.a .ss2-ln.add, .ss2[data-step="1"] .ss2-layer.a .ss2-ln.cm { opacity: 1; }
    .ss2[data-step="1"] .ss2-layer.a .ss2-ln.del, .ss2-layer.b .ss2-ln.del, .ss2-layer.c .ss2-ln.del { color: #6e7681; text-decoration: line-through; }
    .ss2-ln.add b { color: #58a6ff; font-weight: 800; }
    .ss2-flag { margin: 12px 0 0; color: #8b949e; font: 500 16px/1.35 var(--mono); }
    .ss2 > svg { position: absolute; left: 0; top: 0; width: 1920px; height: 1080px; overflow: visible; pointer-events: none; }
    .ss2-g { opacity: 0; transition: opacity .45s; }
    .ss2[data-step="0"] .ss2-g.a, .ss2[data-step="1"] .ss2-g.a,
    .ss2[data-step="2"] .ss2-g.b, .ss2[data-step="3"] .ss2-g.c, .ss2[data-step="4"] .ss2-g.c { opacity: 1; }
    .ss2[data-step="4"] .ss2-code, .ss2[data-step="4"] .ss2-g.c { opacity: .32; }
    .ss2-box { fill: #0d1117; stroke: #30363d; stroke-width: 1.6; }
    .ss2-box.me { stroke: #58a6ff; stroke-width: 2.2; }
    .ss2-box.away { stroke: #6e7681; stroke-dasharray: 6 5; }
    .ss2-t { fill: #f0f6fc; font: 650 20px var(--sans); text-anchor: middle; }
    .ss2-t.sub { fill: #8b949e; font: 500 15px var(--mono); }
    .ss2-lab { fill: #c9d1d9; font: 500 16px var(--mono); }
    .ss2-lab.hi { fill: #cae8ff; font-weight: 700; }
    .ss2-ok { fill: none; stroke: #58a6ff; stroke-width: 3; }
    .ss2-bad { fill: none; stroke: #f0f6fc; stroke-width: 4; stroke-dasharray: 12 8; animation: ss2-march 1.2s linear infinite;
      transition: stroke .45s, opacity .45s, stroke-width .45s; }
    @keyframes ss2-march { to { stroke-dashoffset: -40; } }
    .ss2[data-step="1"] .ss2-bad, .ss2-g.b .ss2-bad, .ss2-g.c .ss2-bad { stroke: #6e7681; stroke-width: 2; opacity: .5; animation: none; }
    .ss2-x { opacity: 0; transition: opacity .45s; }
    .ss2-x line { stroke: #58a6ff; stroke-width: 5; stroke-linecap: round; }
    .ss2-x text { fill: #58a6ff; font: 750 17px var(--mono); }
    .ss2[data-step="1"] .ss2-x, .ss2-g.b .ss2-x, .ss2-g.c .ss2-x { opacity: 1; }
    .ss2-key { transition: transform .8s cubic-bezier(.4,0,.2,1); }
    .ss2-key rect { fill: #cae8ff; stroke: #0d419d; stroke-width: 2; }
    .ss2[data-step="0"] .ss2-key { transform: translate(90px, 180px); }
    .ss2-keyl { fill: #0d1117; font: 800 13px var(--mono); text-anchor: middle; }
    .ss2-note { fill: #8b949e; font: 500 15px var(--mono); }
    .ss2-cap { fill: #c9d1d9; font: 600 17px var(--mono); letter-spacing: .05em; }
    .ss2-chips { position: absolute; left: 110px; top: 760px; width: 1700px; display: flex; gap: 14px; }
    .ss2-chip { flex: 1; border: 1.5px solid #30363d; border-radius: 10px; padding: 8px 14px; background: #0d111788;
      color: #8b949e; font: 500 16px/1.3 var(--mono); opacity: .45; transition: opacity .45s, border-color .45s; }
    .ss2-chip b { display: block; color: #c9d1d9; font: 700 18px/1.3 var(--sans); }
    .ss2-chip.cl { border-style: dashed; }
    .ss2[data-step="0"] .ss2-chip.p22333, .ss2[data-step="1"] .ss2-chip.p22333, .ss2[data-step="2"] .ss2-chip.p21396,
    .ss2[data-step="3"] .ss2-chip.p21621, .ss2[data-step="4"] .ss2-chip { opacity: 1; }
    .ss2[data-step="0"] .ss2-chip.p22333, .ss2[data-step="1"] .ss2-chip.p22333, .ss2[data-step="2"] .ss2-chip.p21396,
    .ss2[data-step="3"] .ss2-chip.p21621 { border-color: #58a6ff; }
    .ss2-ev { position: absolute; left: 110px; top: 862px; display: flex; gap: 14px; align-items: center;
      opacity: 0; visibility: hidden; transition: opacity .45s; }
    .ss2:not([data-step="0"]) .ss2-ev { opacity: 1; visibility: visible; }
    .ss2-lim { position: absolute; left: 760px; top: 858px; width: 1050px; margin: 0; color: #8b949e; font: 500 16px/1.35 var(--mono);
      opacity: 0; transition: opacity .45s; }
    .ss2[data-step="4"] .ss2-lim { opacity: 1; }
    .ss2-foot { position: absolute; left: 110px; right: 110px; top: 950px; margin: 0; color: #f0f6fc;
      font: 600 30px/1.3 var(--sans); opacity: 0; transform: translateY(10px); transition: opacity .5s, transform .5s; }
    .ss2-foot b { color: #58a6ff; }
    .ss2[data-step="4"] .ss2-foot { opacity: 1; transform: none; }
    @media (prefers-reduced-motion: reduce) { .ss2-bad { animation: none; } .ss2-key { transition: none; } }
    body.light .ss2 { color: #1f2328; }
    body.light .ss2 .ck-kicker, body.light .ss2-file b, body.light .ss2-ln.add b, body.light .ss2-foot b,
    body.light .ss2-ln.add::before { color: #0969da; }
    body.light .ss2-code { border-color: #d0d7de; background: #f6f8fae6; }
    body.light .ss2-file { color: #424a53; border-color: #d0d7de; }
    body.light .ss2-ln, body.light .ss2-flag, body.light .ss2-ln.del::before, body.light .ss2-chip, body.light .ss2-lim { color: #59636e; }
    body.light .ss2-ln.del, body.light .ss2-foot, body.light .ss2-chip b { color: #1f2328; }
    body.light .ss2-ln.add { color: #0a3069; }
    body.light .ss2-ln.cm, body.light .ss2[data-step="1"] .ss2-layer.a .ss2-ln.del,
    body.light .ss2-layer.b .ss2-ln.del, body.light .ss2-layer.c .ss2-ln.del { color: #8c959f; }
    body.light .ss2-box { fill: #ffffff; stroke: #d0d7de; }
    body.light .ss2-box.me { stroke: #0969da; }
    body.light .ss2-box.away { stroke: #8c959f; }
    body.light .ss2-t { fill: #1f2328; }
    body.light .ss2-t.sub, body.light .ss2-note { fill: #59636e; }
    body.light .ss2-lab, body.light .ss2-cap { fill: #424a53; }
    body.light .ss2-lab.hi { fill: #0a3069; }
    body.light .ss2-ok { stroke: #0969da; }
    body.light .ss2-bad { stroke: #1f2328; }
    body.light .ss2[data-step="1"] .ss2-bad, body.light .ss2-g.b .ss2-bad, body.light .ss2-g.c .ss2-bad { stroke: #8c959f; }
    body.light .ss2-x line { stroke: #0969da; }
    body.light .ss2-x text { fill: #0969da; }
    body.light .ss2-key rect { fill: #0969da; stroke: #0a3069; }
    body.light .ss2-keyl { fill: #ffffff; }
    body.light .ss2-chip { border-color: #d0d7de; background: #ffffffcc; }
    body.light .ss2[data-step="0"] .ss2-chip.p22333, body.light .ss2[data-step="1"] .ss2-chip.p22333,
    body.light .ss2[data-step="2"] .ss2-chip.p21396, body.light .ss2[data-step="3"] .ss2-chip.p21621 { border-color: #0969da; }
  `,
  build: ({ h, s, kicker, measured, evidenceButton }) => {
    // [PR, state, opened, merged or closed (UTC), +lines, -lines, files, what changed]. Creation cohort, snapshot 2026-12-11T19:20Z.
    const PRS = [
      [21396, "merged", "2026-11-22T08:35:01Z", "2026-11-24T19:29:37Z", 31, 1, 2, "marketplace adapter: no proxy, no redirects"],
      [21621, "merged", "2026-11-27T09:48:40Z", "2026-11-27T15:30:37Z", 57, 1, 2, "policy read bounded at 4 MiB + 1"],
      [22047, "closed", "2026-12-01T09:55:58Z", "2026-12-02T14:31:04Z", 73, 3, 2, "host policy read bound · not merged"],
      [22333, "merged", "2026-12-09T00:46:53Z", "2026-12-09T02:06:33Z", 35, 1, 2, "ADX token request: no redirects"],
    ];
    const hrs = p => (Date.parse(p[3]) - Date.parse(p[2])) / 36e5;
    const merged = PRS.filter(p => p[1] === "merged");
    const mh = merged.map(hrs).sort((a, b) => a - b);
    const median = mh[(mh.length - 1) >> 1];
    const ADD = merged.reduce((a, p) => a + p[4], 0), DEL = merged.reduce((a, p) => a + p[5], 0);
    const FILES = merged.reduce((a, p) => a + p[6], 0);
    const RUNS = 31, OK_RUNS = 19, FAIL_ISSUES = 12;

    const diff = { evidence: {
      kind: "pull", title: "#22333 [self-care:server-soc2] Reject redirects on the ADX OAuth token request",
      href: "https://github.com/githubnext/gh-cao/pull/22333", first: 1, mark: [1],
      outcome: "Merged 2026-12-09 · 1.3 h after opening · +35 −1 in 2 files (client.go, client_test.go)",
      lines: [
        "The optional ADX exporter sent its Entra client secret to a token endpoint whose redirects were not rejected. This draft proposes a one-function fix and a regression test (finding **DATA-11**, low severity, high confidence, `design-gap`). It is proposed only, not deployed or closed.",
      ],
      source: {
        href: "https://github.com/githubnext/gh-cao/blob/0d6d1eb6d0d6a0b42a636e5249096929c9a4cc23/server/internal/adxingest/client.go?plain=1#L69-L81",
        first: 69, mark: [72, 73, 74, 75, 76, 77], file: "server/internal/adxingest/client.go",
        lines: [
          "func (t *tokenTransport) RoundTrip(request *http.Request) (*http.Response, error) {",
          "\tt.mu.Lock()",
          "\tif !t.token.Valid() {",
          "\t\t// The token endpoint receives the client secret, so it uses the same",
          "\t\t// no-redirect policy as ADX service requests.",
          "\t\tctx := context.WithValue(request.Context(), oauth2.HTTPClient, &http.Client{",
          "\t\t\tTransport: t.base, CheckRedirect: noRedirect, Timeout: 20 * time.Second,",
          "\t\t})",
          "\t\ttoken, err := t.credential.Token(ctx)",
          "\t\tif err != nil {",
          "\t\t\tt.mu.Unlock()",
          "\t\t\treturn nil, errors.New(\"ADX application token acquisition failed\")",
          "\t\t}",
        ],
      },
    } }.evidence;
    const pull = { evidence: {
      kind: "pull", title: "#21396 [self-care:server-soc2] Reject redirects and ambient proxies for the local marketplace adapter",
      href: "https://github.com/githubnext/gh-cao/pull/21396", first: 1,
      lines: ["The local marketplace source called the private loopback operator adapter with `http.DefaultClient`, which follows redirects and honors proxy environment variables. This PR gives it the same no-proxy, no-redirect client the sibling adapter calls already use. The change is a low-severity hardening of one request path."],
      outcome: "Merged 2026-11-24 · 58.9 h after opening · +31 −1 in 2 files",
      note: "An unauthenticated loopback GET: no credentials travel on this path.",
      source: { kind: "yaml", title: "self-care-server-soc2.md · safe-outputs",
        href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-server-soc2.md?plain=1#L91-L108",
        first: 91, mark: [96, 97, 102, 103], file: ".github/workflows/self-care-server-soc2.md",
        note: "One draft PR per run, at most 12 files and 50 KiB, Go server code and the two SOC 2 records only.",
        lines: [
          "safe-outputs:",
          "  create-pull-request:",
          "    target-repo: ${{ (inputs.safe_output_mode || 'review') == 'review' && (inputs.safe_output_repo || github.repository) || inputs.target_repo }}",
          "    title-prefix: \"[self-care:server-soc2] \"",
          "    labels: [self-care, self-care:server-soc2]",
          "    draft: true",
          "    max: 1",
          "    expires: 7d",
          "    if-no-changes: ignore",
          "    fallback-as-issue: false",
          "    protected-files: blocked",
          "    max-patch-files: 12",
          "    max-patch-size: 50",
          "    allowed-files:",
          "      - \"server/internal/**/*.go\"",
          "      - \"server/cmd/**/*.go\"",
          "      - \"server/SOC2.md\"",
          "      - \"server/SOC2-CHANGELOG.md\"",
        ] },
    } }.evidence;
    const contract = { evidence: {
      kind: "markdown", title: "self-care-server-soc2.md · what a fix may claim",
      href: "https://github.com/githubnext/gh-cao/blob/e1f901e0d787aeea6f51c3172fcecb0ce17ee848/.github/workflows/self-care-server-soc2.md?plain=1#L244-L253",
      first: 244, mark: [245, 246, 247, 252, 253], file: ".github/workflows/self-care-server-soc2.md",
      note: "Readiness is not attestation: fixes are recorded as proposed, and operating effectiveness stays not-assessed.",
      lines: [
        "limitations. Use the specification's exact statuses. Operating effectiveness",
        "is `not-assessed` unless an independently supplied bounded observation exists;",
        "never infer it from code or tests. Report no compliance percentage,",
        "certification, approved exclusion or risk acceptance.",
        "",
        "When no existing worker PR blocks publication, propose material record updates",
        "in `server/SOC2.md` and append a UTC-dated stable event in",
        "`server/SOC2-CHANGELOG.md`, preserving original observations, operator decisions",
        "and cross-links. Record code fixes as PROPOSED in a draft PR, not deployed or",
        "closed; leave deployment/period evidence and operator decisions pending.",
      ],
    } }.evidence;

    const ln = (cls, text, ...kids) => h("p", { class: `ss2-ln ${cls}` }, text, ...kids);
    const layerA = h("div", { class: "ss2-layer a" },
      h("p", { class: "ss2-file" }, h("span", {}, "server/internal/adxingest/client.go"), h("b", {}, "#22333 · DATA-11")),
      ln("ctx", "func (t *tokenTransport) RoundTrip(request *http.Request) …"),
      ln("ctx", "  if !t.token.Valid() {"),
      ln("del", "    token, err := t.credential.Token(request.Context())"),
      ln("cm", "    // The token endpoint receives the client secret, so it uses"),
      ln("cm", "    // the same no-redirect policy as ADX service requests."),
      ln("add", "    ctx := context.WithValue(request.Context(), oauth2.HTTPClient,"),
      ln("add", "      &http.Client{Transport: t.base, ", h("b", {}, "CheckRedirect: noRedirect"), ","),
      ln("add", "        Timeout: 20 * time.Second})"),
      ln("add", "    token, err := t.credential.Token(ctx)"),
      h("p", { class: "ss2-flag" }, "Excerpt; continuation lines rewrapped to fit. Full hunk: Show evidence."));
    const layerB = h("div", { class: "ss2-layer b" },
      h("p", { class: "ss2-file" }, h("span", {}, "server/internal/server/marketplace.go"), h("b", {}, "#21396 · EXEC-09")),
      ln("del", "  response, err := http.DefaultClient.Do(request)"),
      ln("add", "  client := &http.Client{"),
      ln("add", "    Transport: &http.Transport{", h("b", {}, "Proxy: nil"), "},"),
      ln("add", "    CheckRedirect: func(*http.Request, []*http.Request) error {"),
      ln("add", "      return ", h("b", {}, "http.ErrUseLastResponse")),
      ln("add", "    }}"),
      ln("add", "  defer client.CloseIdleConnections()"),
      ln("add", "  response, err := client.Do(request)"),
      h("p", { class: "ss2-flag" }, "Client literal reflowed onto several lines; tokens unchanged."));
    const layerC = h("div", { class: "ss2-layer c" },
      h("p", { class: "ss2-file" }, h("span", {}, "server/internal/marketplace/marketplace.go"), h("b", {}, "#21621")),
      ln("del", "  data, err := os.ReadFile(path)"),
      ln("add", "  file, err := os.Open(path)"),
      ln("add", "  if err != nil { return nil, fmt.Errorf(\"read CAO policy %q: %w\", …) }"),
      ln("add", "  defer func() { _ = file.Close() }()"),
      ln("cm", "  // Read one byte past the limit so an oversized file is rejected"),
      ln("cm", "  // without materializing it; ParseConfig enforces the limit."),
      ln("add", "  data, err := io.ReadAll(", h("b", {}, "io.LimitReader(file, maxPolicyBytes+1)"), ")"),
      h("p", { class: "ss2-flag" }, "Error branch shortened to one line. maxPolicyBytes is 4 MiB."));

    const box = (cls, x, y, w, hgt, t, sub) => s("g", {},
      s("rect", { class: `ss2-box ${cls}`, x, y, width: w, height: hgt, rx: 12 }),
      s("text", { class: "ss2-t", x: x + w / 2, y: y + (sub ? hgt / 2 - 2 : hgt / 2 + 7) }, t),
      ...(sub ? [s("text", { class: "ss2-t sub", x: x + w / 2, y: y + hgt / 2 + 22 }, sub)] : []));
    const cross = (x, y, label) => s("g", { class: "ss2-x" },
      s("line", { x1: x - 14, y1: y - 14, x2: x + 14, y2: y + 14 }), s("line", { x1: x + 14, y1: y - 14, x2: x - 14, y2: y + 14 }),
      s("text", { x: x + 24, y: y + 6 }, label));

    // Right: consequence. Panel x 1110..1810, y 330..730.
    const gA = s("g", { class: "ss2-g a" },
      s("text", { class: "ss2-cap", x: 1110, y: 352 }, "WHERE THE CLIENT SECRET CAN GO"),
      box("me", 1110, 390, 220, 76, "ADX exporter", "token request"),
      box("", 1560, 390, 250, 76, "Entra token URL", "fixed tenant"),
      box("away", 1560, 600, 250, 76, "elsewhere", "redirect target"),
      s("path", { class: "ss2-ok", d: "M1330 428 H1552", "marker-end": "url(#ss2-arr)" }),
      s("text", { class: "ss2-lab", x: 1350, y: 414 }, "POST client secret"),
      s("path", { class: "ss2-bad", d: "M1685 466 V592" }),
      s("text", { class: "ss2-lab hi", x: 1610, y: 540 }, "3xx"),
      s("path", { class: "ss2-bad", d: "M1330 450 C1420 560 1470 638 1552 638" }),
      s("text", { class: "ss2-lab", x: 1150, y: 590 }, "re-sent with the secret"),
      s("g", { class: "ss2-key" },
        s("rect", { x: 1410, y: 438, width: 64, height: 26, rx: 13 }), s("text", { class: "ss2-keyl", x: 1442, y: 456 }, "secret")),
      cross(1685, 530, "noRedirect"),
      s("text", { class: "ss2-note", x: 1110, y: 718 }, "Before: the default oauth2 client follows the 3xx. No incident claimed."));
    const gB = s("g", { class: "ss2-g b" },
      s("text", { class: "ss2-cap", x: 1110, y: 352 }, "WHERE THE MARKETPLACE CALL CAN GO"),
      box("me", 1110, 390, 220, 76, "dashboard server", "local GET"),
      box("", 1560, 390, 250, 76, "marketplace adapter", "loopback"),
      box("away", 1560, 600, 250, 76, "elsewhere", "redirect target"),
      box("away", 1110, 600, 220, 76, "ambient proxy", "HTTP(S)_PROXY"),
      s("path", { class: "ss2-ok", d: "M1330 428 H1552", "marker-end": "url(#ss2-arr)" }),
      s("path", { class: "ss2-bad", d: "M1685 466 V592" }),
      s("path", { class: "ss2-bad", d: "M1220 466 V592" }),
      cross(1685, 530, "redirect"),
      cross(1220, 530, "Proxy: nil"),
      s("text", { class: "ss2-note", x: 1110, y: 718 }, "No credentials on this path: the change narrows where it can be steered."));
    const gC = s("g", { class: "ss2-g c" },
      s("text", { class: "ss2-cap", x: 1110, y: 352 }, "HOW MUCH OF THE POLICY FILE IS READ"),
      box("me", 1110, 390, 220, 76, "policy file", "on disk"),
      box("", 1560, 390, 250, 76, "ParseConfig", "≤ 4 MiB accepted"),
      box("away", 1110, 600, 220, 76, "oversized file", "> 4 MiB"),
      box("", 1560, 600, 250, 76, "rejected", "after 4 MiB + 1 bytes"),
      s("path", { class: "ss2-ok", d: "M1330 428 H1552", "marker-end": "url(#ss2-arr)" }),
      s("text", { class: "ss2-lab", x: 1350, y: 414 }, "LimitReader 4 MiB + 1"),
      s("path", { class: "ss2-ok", d: "M1330 638 H1552", "marker-end": "url(#ss2-arr)" }),
      s("text", { class: "ss2-lab", x: 1350, y: 624 }, "stops reading at the limit"),
      s("text", { class: "ss2-note", x: 1110, y: 718 }, "Before: os.ReadFile loaded the whole file, then checked size."));

    const chip = p => h("div", { class: `ss2-chip p${p[0]}${p[1] === "closed" ? " cl" : ""}` },
      h("b", {}, `#${p[0]} · ${p[1]} · ${hrs(p).toFixed(1)} h`), `+${p[4]} −${p[5]} · ${p[7]}`);

    const el = h("section", { class: "slide ss2", "data-step": "0" },
      h("header", {},
        kicker("Server and data · SOC 2 readiness worker"),
        h("h2", {}, "Three of four SOC 2 readiness fixes merged; two make server clients refuse redirects"),
        measured({ window: "2026-11-11 → 2026-12-11", snapshot: "2026-12-11",
          values: [["PRs opened", PRS.length], ["merged", merged.length], ["h median to merge", median.toFixed(1)]] })),
      h("div", { class: "ss2-code" }, layerA, layerB, layerC),
      s("svg", { viewBox: "0 0 1920 1080", role: "img",
        "aria-label": "Consequence of each fix: the ADX token request no longer follows a redirect with the client secret; the marketplace call refuses ambient proxies and redirects; the policy read stops after 4 MiB plus one byte." },
        s("defs", {}, s("marker", { id: "ss2-arr", viewBox: "0 0 10 10", refX: 9, refY: 5, markerWidth: 7, markerHeight: 7, orient: "auto" },
          s("path", { d: "M0 0 L10 5 L0 10 z", fill: "#58a6ff" }))),
        gA, gB, gC),
      h("div", { class: "ss2-chips" }, ...PRS.map(chip)),
      h("div", { class: "ss2-ev" }, evidenceButton(diff), evidenceButton(pull), evidenceButton(contract)),
      h("p", { class: "ss2-lim" },
        `Merged ≠ deployed: each fix is recorded as proposed, operating effectiveness not assessed, no attestation. ${RUNS} runs (${OK_RUNS} succeeded) and ${FAIL_ISSUES} run-failure issues are not counted as work.`),
      h("p", { class: "ss2-foot" },
        `${merged.length} merged fixes, +${ADD} −${DEL} in ${FILES} files: `, h("b", {}, "none changed more than 9 production lines"), ", each with a regression test."));

    const TOTAL = 4;
    let step = 0;
    const show = k => { step = Math.max(0, Math.min(TOTAL, k)); el.dataset.step = String(step); };
    const STEPS = [
      "Before #22333: the ADX exporter fetched its token with the default oauth2 client, so a 3xx from the token URL would carry the client secret to wherever it pointed.",
      "After #22333: the token request uses an HTTP client with CheckRedirect set to noRedirect; the detour is refused and the secret stays on the fixed Entra path.",
      "#21396: the local marketplace call drops http.DefaultClient for a client with no ambient proxy and no redirects.",
      "#21621: the CAO policy file is read through a 4 MiB plus one byte LimitReader, so an oversized file is rejected without loading it whole.",
      `All four PRs: ${merged.length} merged with a median of ${median.toFixed(1)} hours, #22047 closed unmerged. Merged is not deployed, and readiness is not attestation.`,
    ];
    return {
      id: "server-soc2",
      group: "server",
      el,
      notes: `What: The SOC 2 readiness worker opened ${PRS.length} draft pull requests in the month and ${merged.length} merged, +${ADD} −${DEL} across ${FILES} files, median ${median.toFixed(1)} hours to merge. Two of the merged fixes make server HTTP clients refuse redirects; the third bounds a policy-file read.\nWhy: The sharpest one, #22333, is the ADX token request: it carries the Entra client secret, and before the fix the oauth2 library's default client would have followed a redirect with it. The token URL is fixed and validated, so this is defence in depth, not a reported incident.\nWhen: One draft PR per run, at most 12 files and 50 KiB, and the workflow records every fix as proposed, not deployed. #22047, a second bounded-read fix, was closed unmerged.\nMeasured: PRs titled [self-care:server-soc2] opened 2026-11-11 to 2026-12-11, diffs from GitHub, snapshot 2026-12-11. ${RUNS} runs, ${OK_RUNS} successful, and ${FAIL_ISSUES} run-failure issues are not output. Operating effectiveness is not assessed; nothing here is a SOC 2 attestation.`,
      reading: {
        summary: `From 2026-11-11 to 2026-12-11 the SOC 2 readiness worker opened ${PRS.length} draft pull requests; ${merged.length} merged (+${ADD} −${DEL} in ${FILES} files, median ${median.toFixed(1)} h to merge). Two merged fixes make server clients refuse redirects, one of them on the ADX OAuth token request that carries a client secret; the third bounds a policy-file read.`,
        blocks: [
          { type: "table", caption: "Pull requests titled [self-care:server-soc2] (creation cohort, snapshot 2026-12-11)",
            columns: ["PR", "Outcome", "Hours open", "Lines", "Change"],
            rows: PRS.map(p => [`#${p[0]}`, p[1], hrs(p).toFixed(1), `+${p[4]} −${p[5]}`, p[7]]) },
          { type: "text", text: "Before #22333 the ADX exporter called credential.Token with the request context, so the oauth2 library's default HTTP client would follow a 3xx from the token endpoint and resend the client secret. After it, the token request uses an http.Client with CheckRedirect: noRedirect and a 20-second timeout. #21396 replaced http.DefaultClient for the loopback marketplace adapter with a client that ignores ambient proxies and does not follow redirects. #21621 reads the CAO policy through io.LimitReader(file, maxPolicyBytes+1) so a file over 4 MiB is rejected without loading it whole." },
          { type: "text", text: `Limits: merged is not deployed; the workflow records each fix as proposed and leaves operating effectiveness not assessed, with no compliance percentage or attestation. ${RUNS} runs (${OK_RUNS} successful) and ${FAIL_ISSUES} run-failure issues are not counted as work.` },
        ],
      },
      enter: dir => show(dir < 0 ? TOTAL : 0),
      still: () => show(TOTAL),
      onNext: () => (step < TOTAL ? (show(step + 1), true) : false),
      onPrev: () => (step > 0 ? (show(step - 1), true) : false),
      steps: () => [step, TOTAL],
      describe: k => STEPS[k],
    };
  },
});
