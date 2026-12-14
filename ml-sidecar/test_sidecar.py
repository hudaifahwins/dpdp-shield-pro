import fitz
from fastapi.testclient import TestClient

from app import app


def _make_valid_verhoeff(prefix: str) -> str:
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
    for digit in "0123456789":
        cand = prefix + digit
        c = 0
        for i, ch in enumerate(reversed(cand)):
            c = d[c][p[i % 8][int(ch)]]
        if c == 0:
            return cand
    return prefix + "0"


def test_pdf_uidai_mask_strips_raw_aadhaar_text_layer():
    aadhaar = _make_valid_verhoeff("23456789123")
    last4 = aadhaar[-4:]

    src = fitz.open()
    page = src.new_page()
    page.insert_text((72, 72), f"Patient Name: Ramesh Kumar\nAadhaar: {aadhaar}\nHbA1c: 6.4%")
    pdf_bytes = src.tobytes()
    src.close()

    client = TestClient(app)
    resp = client.post(
        "/v1/documents/redact",
        files={"file": ("pathology.pdf", pdf_bytes, "application/pdf")},
        data={"aadhaar_mode": "uidai_mask_first_8", "flatten": "false"},
    )
    assert resp.status_code == 200
    assert "X-Rakshak-Redaction-Receipt" in resp.headers

    out_doc = fitz.open(stream=resp.content, filetype="pdf")
    extracted = out_doc[0].get_text("text")
    out_doc.close()

    assert aadhaar not in extracted
    assert aadhaar[:8] not in extracted
    assert last4 in extracted
    assert "Ramesh Kumar" not in extracted
