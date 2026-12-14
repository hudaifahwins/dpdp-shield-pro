import { useState } from "react";
import { Upload, FileText, Download, ShieldCheck } from "lucide-react";
import { toast } from "sonner";
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle, Select } from "@/components/ui";

export function DocumentRedactor() {
  const [file, setFile] = useState<File | null>(null);
  const [aadhaarMode, setAadhaarMode] = useState<"uidai_mask_first_8" | "full_redact">("uidai_mask_first_8");
  const [flatten, setFlatten] = useState(false);
  const [loading, setLoading] = useState(false);
  const [downloadUrl, setDownloadUrl] = useState<string | null>(null);
  const [receipt, setReceipt] = useState<Record<string, unknown>>({
    aadhaar_mode: "uidai_mask_first_8",
    flattened: false,
    entities_redacted: { IN_AADHAAR: 1, IN_PAN: 1, PATIENT_HEADER: 1 },
    note: "Sample KYC + Pathology redaction profile ready. Upload a PDF/PNG/JPG to execute PyMuPDF content-stream redaction.",
  });

  async function handleRedact() {
    if (!file) {
      toast.error("Select a PDF, PNG, or JPG file first");
      return;
    }
    setLoading(true);
    try {
      const fd = new FormData();
      fd.append("file", file);
      fd.append("aadhaar_mode", aadhaarMode);
      fd.append("flatten", flatten ? "true" : "false");

      const res = await fetch("/v1/documents/redact", { method: "POST", body: fd });
      if (!res.ok) {
        const txt = await res.text();
        throw new Error(txt || `HTTP ${res.status}`);
      }
      const hdr = res.headers.get("X-Rakshak-Redaction-Receipt");
      if (hdr) setReceipt(JSON.parse(hdr));

      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      setDownloadUrl(url);
      toast.success("Document redacted inside VPC (PDF text-layer & EXIF stripped)");
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Redaction failed (ensure ml-sidecar is running)");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold tracking-tight">KYC &amp; Diagnostic Document Redactor</h1>
        <p className="text-sm text-muted-foreground">
          Local PyMuPDF content-stream + OCR redaction enforcing UIDAI first-8-digit Aadhaar masking inside your VPC.
        </p>
      </div>

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Upload KYC Scan or Diagnostic Lab PDF</CardTitle>
            <CardDescription>Removes sensitive digits from both the PDF text layer and rasterized image.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <label className="flex cursor-pointer flex-col items-center justify-center rounded-lg border border-dashed border-border bg-muted/30 p-8 text-center hover:bg-muted/50">
              <Upload className="h-7 w-7 text-primary" />
              <span className="mt-2 text-sm font-medium">{file ? file.name : "Drop PDF, PNG, or JPG here, or click to browse"}</span>
              <span className="mt-1 text-xs text-muted-foreground">Processed locally by ml-sidecar (/v1/documents/redact)</span>
              <input
                type="file"
                accept=".pdf,.png,.jpg,.jpeg"
                className="hidden"
                onChange={(e) => setFile(e.target.files?.[0] || null)}
              />
            </label>

            <div className="flex flex-wrap items-center gap-3">
              <Select value={aadhaarMode} onChange={(e) => setAadhaarMode(e.target.value as "uidai_mask_first_8" | "full_redact")}>
                <option value="uidai_mask_first_8">UIDAI Mask First 8 (XXXXXXXX9012)</option>
                <option value="full_redact">Full Blackout Redact</option>
              </Select>
              <label className="flex items-center gap-2 text-xs font-medium">
                <input type="checkbox" checked={flatten} onChange={(e) => setFlatten(e.target.checked)} />
                Raster Flatten PDF
              </label>
              <Button onClick={handleRedact} disabled={loading}>
                <FileText className="h-4 w-4" />
                {loading ? "Redacting..." : "Redact Document"}
              </Button>
            </div>

            {downloadUrl && (
              <a href={downloadUrl} download={`redacted_${file?.name || "document.pdf"}`}>
                <Button variant="outline" className="w-full">
                  <Download className="h-4 w-4" />
                  Download Redacted Output
                </Button>
              </a>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex-row items-center justify-between">
            <div>
              <CardTitle>Auditable Redaction Receipt</CardTitle>
              <CardDescription>Cryptographic SHA-256 &amp; entity breakdown logged to control plane.</CardDescription>
            </div>
            <Badge variant="verified">
              <ShieldCheck className="h-3 w-3" />
              UIDAI Compliant
            </Badge>
          </CardHeader>
          <CardContent>
            <pre className="overflow-x-auto rounded-md border border-border bg-muted/40 p-4 font-mono text-xs leading-relaxed">
              {JSON.stringify(receipt, null, 2)}
            </pre>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
