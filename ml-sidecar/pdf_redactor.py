import hashlib
import io
import json
import os
import re
import time
from typing import Any, Dict, List, Tuple

import fitz  # PyMuPDF
from PIL import Image, ImageDraw

RE_AADHAAR = re.compile(r"\b([2-9]\d{3})([\s-]?)(\d{4})([\s-]?)(\d{4})\b")
RE_PAN = re.compile(r"\b[A-Z]{3}[PCHABGJLFT][A-Z][0-9]{4}[A-Z]\b")
RE_ABHA = re.compile(r"\b\d{2}-\d{4}-\d{4}-\d{4}\b")
RE_GSTIN = re.compile(r"\b[0-3][0-9][A-Z]{5}[0-9]{4}[A-Z][1-9A-Z]Z[0-9A-Z]\b")
RE_MOBILE = re.compile(r"(?:\+91[\s-]?|0)?([6-9]\d{9})\b")
RE_EMAIL = re.compile(r"\b[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}\b")
RE_HEADER = re.compile(r"(?i)(?:Patient\s+Name|UHID|Lab\s+No)\s*:\s*[^\n]+")


def _verhoeff_ok(num: str) -> bool:
    d = [
        [0, 1, 2, 3, 4, 5, 6, 7, 8, 9],
        [1, 2, 3, 4, 0, 6, 7, 8, 9, 5],
        [2, 3, 4, 0, 1, 7, 8, 9, 5, 6],
        [3, 4, 0, 1, 2, 8, 9, 5, 6, 7],
        [4, 0, 1, 2, 3, 9, 5, 6, 7, 8],
        [5, 9, 8, 7, 6, 0, 4, 3, 2, 1],
        [6, 5, 9, 8, 7, 1, 0, 4, 3, 2],
        [7, 6, 5, 9, 8, 2, 1, 0, 4, 3],
        [8, 7, 6, 5, 9, 3, 2, 1, 0, 4],
        [9, 8, 7, 6, 5, 4, 3, 2, 1, 0],
    ]
    p = [
        [0, 1, 2, 3, 4, 5, 6, 7, 8, 9],
        [1, 5, 7, 6, 2, 8, 3, 0, 9, 4],
        [5, 8, 0, 3, 7, 9, 6, 1, 4, 2],
        [8, 9, 1, 6, 0, 4, 3, 5, 2, 7],
        [9, 4, 5, 3, 1, 2, 6, 8, 7, 0],
        [4, 2, 8, 6, 5, 7, 3, 9, 0, 1],
        [2, 7, 9, 3, 8, 0, 6, 4, 1, 5],
        [7, 0, 4, 6, 9, 1, 3, 2, 5, 8],
    ]
    c = 0
    for i, ch in enumerate(reversed(num)):
        c = d[c][p[i % 8][int(ch)]]
    return c == 0


def redact_pdf_bytes(
    data: bytes,
    aadhaar_mode: str = "uidai_mask_first_8",
    flatten: bool = False,
) -> Tuple[bytes, Dict[str, Any]]:
    doc = fitz.open(stream=data, filetype="pdf")
    counts: Dict[str, int] = {}

    scanned_pages_ocr = 0
    for page in doc:
        page_text = page.get_text("text")

        # Scanned image-only PDF fallback: render page at 200 DPI and run Tesseract OCR redaction
        if not page_text.strip():
            scanned_pages_ocr += 1
            pix = page.get_pixmap(dpi=200)
            redacted_png, img_receipt = redact_image_bytes(pix.tobytes("png"), aadhaar_mode=aadhaar_mode)
            for k, v in (img_receipt.get("entities_redacted") or {}).items():
                counts[k] = counts.get(k, 0) + v
            page.clean_contents()
            page.insert_image(page.rect, stream=redacted_png)
            continue

        # 1. Aadhaar: true content-stream redaction (removes underlying text layer bytes)
        for m in RE_AADHAAR.finditer(page_text):
            full = m.group(0)
            digits = re.sub(r"\D", "", full)
            if len(digits) == 12 and _verhoeff_ok(digits):
                counts["IN_AADHAAR"] = counts.get("IN_AADHAAR", 0) + 1
                last4 = digits[-4:]
                rects = page.search_for(full)
                for r in rects:
                    if aadhaar_mode == "uidai_mask_first_8":
                        page.add_redact_annot(r, text=f"XXXXXXXX{last4}", fill=(0, 0, 0), text_color=(1, 1, 1))
                    else:
                        page.add_redact_annot(r, fill=(0, 0, 0))

        # 2. PAN, ABHA, GSTIN, Mobile, Email, Patient Headers
        for label, pat in [
            ("IN_PAN", RE_PAN),
            ("IN_ABHA", RE_ABHA),
            ("IN_GSTIN", RE_GSTIN),
            ("IN_MOBILE", RE_MOBILE),
            ("EMAIL", RE_EMAIL),
            ("PATIENT_HEADER", RE_HEADER),
        ]:
            for m in pat.finditer(page_text):
                val = m.group(0)
                counts[label] = counts.get(label, 0) + 1
                for r in page.search_for(val):
                    page.add_redact_annot(r, fill=(0, 0, 0))

        page.apply_redactions()

    # Optional raster flattening
    if flatten:
        flat_doc = fitz.open()
        for page in doc:
            pix = page.get_pixmap(dpi=150)
            new_page = flat_doc.new_page(width=page.rect.width, height=page.rect.height)
            new_page.insert_image(page.rect, stream=pix.tobytes("png"))
        doc.close()
        doc = flat_doc

    # Strip PDF metadata
    doc.set_metadata({})
    out_bytes = doc.tobytes(garbage=4, deflate=True)
    doc.close()

    receipt = {
        "aadhaar_mode": aadhaar_mode,
        "flattened": flatten,
        "scanned_pages_ocr": scanned_pages_ocr,
        "entities_redacted": counts,
        "sha256": hashlib.sha256(out_bytes).hexdigest(),
        "timestamp_utc": int(time.time()),
    }
    return out_bytes, receipt


def redact_image_bytes(data: bytes, aadhaar_mode: str = "uidai_mask_first_8") -> Tuple[bytes, Dict[str, Any]]:
    img = Image.open(io.BytesIO(data)).convert("RGB")
    counts: Dict[str, int] = {}

    try:
        import pytesseract  # type: ignore

        ocr = pytesseract.image_to_data(img, output_type=pytesseract.Output.DICT)
        draw = ImageDraw.Draw(img)
        n = len(ocr["text"])
        for i in range(n):
            txt = (ocr["text"][i] or "").strip()
            if not txt:
                continue
            digits = re.sub(r"\D", "", txt)
            if len(digits) == 12 and _verhoeff_ok(digits):
                counts["IN_AADHAAR"] = counts.get("IN_AADHAAR", 0) + 1
                x, y, w, h = ocr["left"][i], ocr["top"][i], ocr["width"][i], ocr["height"][i]
                w_mask = int(w * 0.68) if aadhaar_mode == "uidai_mask_first_8" else w
                draw.rectangle([x, y, x + w_mask, y + h], fill=(0, 0, 0))
            elif RE_PAN.match(txt) or RE_EMAIL.match(txt):
                counts["PII"] = counts.get("PII", 0) + 1
                x, y, w, h = ocr["left"][i], ocr["top"][i], ocr["width"][i], ocr["height"][i]
                draw.rectangle([x, y, x + w, y + h], fill=(0, 0, 0))
    except Exception:
        pass

    buf = io.BytesIO()
    # Save without EXIF metadata
    img.save(buf, format="PNG")
    out_bytes = buf.getvalue()
    receipt = {
        "aadhaar_mode": aadhaar_mode,
        "exif_stripped": True,
        "entities_redacted": counts,
        "sha256": hashlib.sha256(out_bytes).hexdigest(),
        "timestamp_utc": int(time.time()),
    }
    return out_bytes, receipt
