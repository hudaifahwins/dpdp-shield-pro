import json
from typing import Optional
from fastapi import FastAPI, File, Form, HTTPException, Response, UploadFile
from pydantic import BaseModel

from ner_engine import detect_contextual, init_engine
from pdf_redactor import redact_image_bytes, redact_pdf_bytes

app = FastAPI(title="Rakshak AI ML/OCR Sidecar", version="1.0.0")


class NERRequest(BaseModel):
    text: str


@app.on_event("startup")
def _startup() -> None:
    init_engine()


@app.get("/health")
def health():
    return {"status": "ok", "engine": init_engine()}


@app.post("/v1/ner/detect")
def ner_detect(req: NERRequest):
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
):
    raw = await file.read()
    if not raw:
        raise HTTPException(status_code=400, detail="empty file")

    fname = (file.filename or "").lower()
    ctype = (file.content_type or "").lower()

    if fname.endswith(".pdf") or "pdf" in ctype or raw[:4] == b"%PDF":
        out_bytes, receipt = redact_pdf_bytes(raw, aadhaar_mode=aadhaar_mode, flatten=flatten)
        media = "application/pdf"
    elif fname.endswith((".png", ".jpg", ".jpeg")) or "image/" in ctype:
        out_bytes, receipt = redact_image_bytes(raw, aadhaar_mode=aadhaar_mode)
        media = "image/png"
    else:
        raise HTTPException(status_code=415, detail="unsupported document type; upload PDF, PNG, or JPG")

    return Response(
        content=out_bytes,
        media_type=media,
        headers={
            "X-Rakshak-Redaction-Receipt": json.dumps(receipt),
            "Content-Disposition": f'attachment; filename="redacted_{file.filename or "document"}"',
        },
    )
