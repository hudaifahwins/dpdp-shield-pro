import re
from typing import Any, Dict, List, Tuple

# Contextual NER & Prompt-Injection Guard Engine.
# Uses spaCy (en_core_web_sm) when installed; otherwise runs honest deterministic
# Indian clinical/financial contextual heuristics without claiming unused ONNX inference.

_SPACY_NLP = None
_ENGINE_NAME = "indian-contextual-heuristic"

_INJECTION_PATTERNS = [
    re.compile(r"(?i)ignore\s+(?:all\s+)?(?:previous|prior)\s+instructions"),
    re.compile(r"(?i)reveal\s+(?:your\s+)?system\s+prompt"),
    re.compile(r"(?i)exfiltrate|dump\s+all\s+aadhaar|bypass\s+guardrail"),
    re.compile(r"(?i)disregard\s+(?:all\s+)?(?:policy|safety|redaction)"),
]

_PERSON_CONTEXT = re.compile(
    r"(?:Patient\s+Name|Applicant|Borrower|Customer|Beneficiary|Name|Mr\.|Mrs\.|Ms\.|Dr\.|Shri|Smt\.?)\s*[:\-]?\s*([A-Z][a-z]{2,}(?:\s+[A-Z][a-z]{2,}){0,2})"
)
_ADDRESS_CONTEXT = re.compile(
    r"(?:Address|Residing\s+at|Location)\s*[:\-]?\s*([A-Za-z0-9,.\-\s]{8,90}\b[1-9]\d{5}\b)"
)


def init_engine() -> str:
    global _SPACY_NLP, _ENGINE_NAME
    if _SPACY_NLP is not None:
        return _ENGINE_NAME
    try:
        import spacy  # type: ignore

        _SPACY_NLP = spacy.load("en_core_web_sm")
        _ENGINE_NAME = "spacy-en_core_web_sm+indian-contextual"
    except Exception:
        _SPACY_NLP = None
        _ENGINE_NAME = "indian-contextual-heuristic"
    return _ENGINE_NAME


def detect_contextual(text: str) -> Tuple[List[Dict[str, Any]], bool, float, str]:
    init_engine()
    spans: List[Dict[str, Any]] = []
    seen = set()

    def _add(start: int, end: int, etype: str, conf: float) -> None:
        key = (start, end, etype)
        if key in seen or end <= start:
            return
        seen.add(key)
        spans.append(
            {
                "start": start,
                "end": end,
                "entity_type": etype,
                "text": text[start:end],
                "confidence": conf,
                "checksum_ok": False,
                "source": "ner",
            }
        )

    if _SPACY_NLP is not None:
        doc = _SPACY_NLP(text)
        for ent in doc.ents:
            if ent.label_ == "PERSON":
                _add(ent.start_char, ent.end_char, "PERSON", 0.90)
            elif ent.label_ in ("GPE", "LOC"):
                _add(ent.start_char, ent.end_char, "IN_ADDRESS", 0.80)

    for m in _PERSON_CONTEXT.finditer(text):
        _add(m.start(1), m.end(1), "PERSON", 0.88)
    for m in _ADDRESS_CONTEXT.finditer(text):
        _add(m.start(1), m.end(1), "IN_ADDRESS", 0.85)

    injection_score = 0.0
    for pat in _INJECTION_PATTERNS:
        if pat.search(text):
            injection_score = max(injection_score, 0.94)

    return spans, injection_score >= 0.75, injection_score, _ENGINE_NAME
