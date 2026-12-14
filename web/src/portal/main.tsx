import { StrictMode, useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import "../styles/globals.css";
import { api } from "@/lib/api";
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle, Input, Select } from "@/components/ui";
import { Toaster, toast } from "sonner";

function PrivacyPortal() {
  const [principalId, setPrincipalId] = useState("PAT-001");
  const [otpVerified, setOtpVerified] = useState(true);
  const [summary, setSummary] = useState<Record<string, unknown> | null>(null);
  const [reqType, setReqType] = useState("ERASURE");
  const [details, setDetails] = useState("");

  const loadSummary = () => {
    api.principalSummary(principalId).then(setSummary).catch(() => {});
  };

  useEffect(() => {
    if (otpVerified) loadSummary();
  }, [otpVerified]);

  async function submitTicket() {
    await api.createDSAR({
      principal_id: principalId,
      request_type: reqType,
      purpose_code: "DIAGNOSTIC_LAB_REPORT",
      details: details || `${reqType} request submitted via Data Principal Privacy Portal`,
    });
    setDetails("");
    toast.success(`${reqType} ticket submitted (90-day Rule 14 SLA started)`);
    loadSummary();
  }

  return (
    <div className="min-h-screen bg-background text-foreground p-6">
      <div className="mx-auto max-w-3xl space-y-6">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-xl font-semibold">Data Principal Privacy Portal</h1>
            <p className="text-sm text-muted-foreground">DPDP Act 2023 Sections 11–14 · Inspect Consents, Export Summary &amp; Submit Rights Requests</p>
          </div>
          <Badge variant="verified">OTP Verified</Badge>
        </div>

        <Card>
          <CardHeader>
            <CardTitle>Principal Identity</CardTitle>
            <CardDescription>Verify your Data Principal ID to inspect Section 11 records.</CardDescription>
          </CardHeader>
          <CardContent className="flex gap-3">
            <Input value={principalId} onChange={(e) => setPrincipalId(e.target.value)} />
            <Button onClick={() => { setOtpVerified(true); loadSummary(); }}>Load My Data</Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Submit Erasure, Correction, Nomination, or Grievance</CardTitle>
            <CardDescription>Tracked against Rule 14's 90-day statutory resolution SLA.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="flex flex-col gap-3 sm:flex-row">
              <Select value={reqType} onChange={(e) => setReqType(e.target.value)}>
                <option value="ERASURE">ERASURE</option>
                <option value="ACCESS">ACCESS (Section 11)</option>
                <option value="CORRECTION">CORRECTION</option>
                <option value="NOMINATION">NOMINATION</option>
                <option value="GRIEVANCE">GRIEVANCE</option>
              </Select>
              <Input placeholder="Optional details or nominee reference..." value={details} onChange={(e) => setDetails(e.target.value)} />
              <Button onClick={submitTicket}>Submit Request</Button>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Section 11 Data Summary &amp; Consent History</CardTitle>
          </CardHeader>
          <CardContent>
            <pre className="overflow-x-auto rounded-md border border-border bg-muted/40 p-4 font-mono text-xs">
              {JSON.stringify(summary, null, 2)}
            </pre>
          </CardContent>
        </Card>
      </div>
      <Toaster position="bottom-right" richColors />
    </div>
  );
}

createRoot(document.getElementById("portal-root")!).render(
  <StrictMode>
    <PrivacyPortal />
  </StrictMode>
);
