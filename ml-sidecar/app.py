import asyncio
import hmac
import json
import os
import re
from typing import Optional
from fastapi import FastAPI, File, Form, Header, HTTPException, Response, UploadFile
from pydantic import BaseModel

from ner_engine import detect_contextual, init_engine
from pdf_redactor import redact_image_bytes, redact_pdf_bytes

MAX_UPLOAD_BYTES = 15 * 1024 * 1024
SAFE_FILENAME_RE = re.compile(r"[^A-Za-z0-9._-]")
SIDECAR_SECRET = os.getenv("RAKSHAK_SIDECAR_SECRET", "").strip()

app = FastAPI(title="Rakshak AI ML/OCR Sidecar", version="1.0.0")


def _verify_internal_key(x_rakshak_internal_key: Optional[str]) -> None:
    if SIDECAR_SECRET and not hmac.compare_digest(x_rakshak_internal_key or "", SIDECAR_SECRET):
        raise HTTPException(status_code=401, detail="unauthorized internal sidecar call")


class NERRequest(BaseModel):
    text: str


@app.on_event("startup")
def _startup() -> None:
    init_engine()


@app.get("/health")
def health():
    return {"status": "ok", "engine": init_engine()}


@app.post("/v1/ner/detect")
def ner_detect(req: NERRequest, x_rakshak_internal_key: Optional[str] = Header(default=None)):
    _verify_internal_key(x_rakshak_internal_key)
    spans, inj, score, engine = detect_contextual(req.text)
    return {
        "spans": spans,
        "prompt_injection": inj,
        "injection_score": score,
        "engine": engine,
    }


@app.post("/v1/documents/redact")
async def redact_document(
    file: UploadFile = File(...),
    aadhaar_mode: str = Form("uidai_mask_first_8"),
    flatten: bool = Form(False),
    x_rakshak_internal_key: Optional[str] = Header(default=None),
):
    _verify_internal_key(x_rakshak_internal_key)
    raw = await file.read(MAX_UPLOAD_BYTES + 1)
    if not raw:
        raise HTTPException(status_code=400, detail="empty file")
    if len(raw) > MAX_UPLOAD_BYTES:
        raise HTTPException(status_code=413, detail="file exceeds 15 MB limit")

    safe_name = SAFE_FILENAME_RE.sub("_", (file.filename or "document"))[:120]
    fname = safe_name.lower()
    ctype = (file.content_type or "").lower()

    if fname.endswith(".pdf") or "pdf" in ctype or raw[:4] == b"%PDF":
        out_bytes, receipt = await asyncio.to_thread(redact_pdf_bytes, raw, aadhaar_mode=aadhaar_mode, flatten=flatten)
        media = "application/pdf"
    elif fname.endswith((".png", ".jpg", ".jpeg")) or "image/" in ctype:
        out_bytes, receipt = await asyncio.to_thread(redact_image_bytes, raw, aadhaar_mode=aadhaar_mode)
        media = "image/png"
    else:
        raise HTTPException(status_code=415, detail="unsupported document type; upload PDF, PNG, or JPG")

    return Response(
        content=out_bytes,
        media_type=media,
        headers={
            "X-Rakshak-Redaction-Receipt": json.dumps(receipt),
            "Content-Disposition": f'attachment; filename="redacted_{safe_name}"',
        },
    )
