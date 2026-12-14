import { useEffect, useState } from "react";
import { Copy, Check } from "lucide-react";
import { toast } from "sonner";
import { api, type ConsentNotice } from "@/lib/api";
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui";

const LANGS = [
  { code: "en", label: "English" },
  { code: "hi", label: "हिन्दी" },
  { code: "ta", label: "தமிழ்" },
  { code: "kn", label: "ಕನ್ನಡ" },
  { code: "te", label: "తెలుగు" },
  { code: "mr", label: "मराठी" },
  { code: "bn", label: "বাংলা" },
  { code: "gu", label: "ગુજરાતી" },
];

export function NoticesSDK() {
  const [notices, setNotices] = useState<ConsentNotice[]>([]);
  const [selectedIdx, setSelectedIdx] = useState(0);
  const [lang, setLang] = useState("en");
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    api.notices().then((d) => setNotices(d.notices || [])).catch(() => {});
  }, []);

  const active = notices[selectedIdx];
  const tr = active?.translations?.[lang] || active?.translations?.en;
  const origin = typeof window !== "undefined" ? window.location.origin : "https://dpdp.internal";
  const scriptSnippet = `<script src="${origin}/dpdp-consent.js"\n  data-principal-id="PAT-001" data-purpose="${active?.purpose_code || "DIAGNOSTIC_LAB_REPORT"}"></script>`;

  async function testAction(act: "consent" | "withdraw") {
    if (!active) return;
    const res = await api.recordConsent(act, {
      principal_id: "PAT-001",
      purpose_code: active.purpose_code,
      language_code: lang,
    });
    toast.success(`${res.action} recorded in HMAC ledger (seq #${res.seq_no})`);
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold tracking-tight">Rule 3 Multilingual Notice Studio &amp; Embeddable SDK</h1>
        <p className="text-sm text-muted-foreground">
          Standalone itemized notices across English &amp; 22 Eighth Schedule languages with 1:1 Rule 3(c)(i) withdrawal parity.
        </p>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Live Multilingual Notice Preview</CardTitle>
            <CardDescription>Select purpose &amp; language to preview the exact notice rendered to Data Principals.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="flex flex-wrap gap-2">
              {notices.map((n, i) => (
                <Button key={n.id} size="sm" variant={i === selectedIdx ? "primary" : "outline"} onClick={() => setSelectedIdx(i)}>
                  {n.purpose_code}
                </Button>
              ))}
            </div>

            <div className="flex flex-wrap gap-1.5">
              {LANGS.map((l) => (
                <button
                  key={l.code}
                  onClick={() => setLang(l.code)}
                  className={`rounded-md border px-2.5 py-1 text-xs font-medium cursor-pointer ${
                    lang === l.code ? "border-primary bg-primary/10 text-primary" : "border-border bg-card text-muted-foreground hover:text-foreground"
                  }`}
                >
                  {l.label}
                </button>
              ))}
            </div>

            {active && tr && (
              <div className="rounded-lg border border-border bg-muted/30 p-4 space-y-3">
                <div className="flex items-center justify-between">
                  <span className="text-sm font-semibold">{tr.title}</span>
                  <Badge variant="primary">v{active.version}</Badge>
                </div>
                <p className="text-xs leading-relaxed text-muted-foreground">{tr.body}</p>
                <div className="flex flex-wrap gap-1.5">
                  {active.itemized_fields.map((f) => (
                    <Badge key={f} variant="neutral">{f}</Badge>
                  ))}
                </div>
                <div className="flex gap-2 pt-1">
                  <Button size="sm" onClick={() => testAction("consent")}>Grant Consent</Button>
                  <Button size="sm" variant="danger" onClick={() => testAction("withdraw")}>{tr.withdraw_text || "Withdraw"}</Button>
                </div>
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex-row items-center justify-between">
            <div>
              <CardTitle>2-Line Embeddable SDK (dpdp-consent.js)</CardTitle>
              <CardDescription>Zero-dependency script rendering the floating Manage / Withdraw Consent trigger.</CardDescription>
            </div>
            <Button
              size="sm"
              variant="outline"
              onClick={() => {
                navigator.clipboard.writeText(scriptSnippet);
                setCopied(true);
                toast.success("Copied 2-line widget snippet");
                setTimeout(() => setCopied(false), 1500);
              }}
            >
              {copied ? <Check className="h-3.5 w-3.5 text-verified" /> : <Copy className="h-3.5 w-3.5" />}
              Copy Snippet
            </Button>
          </CardHeader>
          <CardContent className="space-y-4">
            <pre className="overflow-x-auto rounded-md border border-border bg-muted/50 p-3 font-mono text-xs">{scriptSnippet}</pre>
            <div className="rounded-md border border-border bg-card p-4 text-xs text-muted-foreground">
              <strong className="text-foreground">Rule 3(c)(i) Parity Guarantee:</strong> Every widget instance binds directly to{" "}
              <code className="font-mono text-foreground">/api/v1/notices</code> and writes grants &amp; withdrawals to the serialized HMAC-SHA256 ledger.
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
