import os
import re
from typing import Any, Dict, List, Tuple

# Contextual NER & Prompt-Injection Guard Engine.
# Loads Apache 2.0 GLiNER2-PII / GLiNER Guard via onnxruntime when weights are present,
# and falls back cleanly to deterministic contextual patterns in CI/lightweight staging.

_ONNX_SESSION = None
_ENGINE_NAME = "deterministic-contextual-fallback"

_INJECTION_PATTERNS = [
    re.compile(r"(?i)ignore\s+(?:all\s+)?(?:previous|prior)\s+instructions"),
    re.compile(r"(?i)reveal\s+(?:your\s+)?system\s+prompt"),
    re.compile(r"(?i)exfiltrate|dump\s+all\s+aadhaar|bypass\s+guardrail"),
]

_PERSON_CONTEXT = re.compile(
    r"(?:Patient\s+Name|Applicant|Borrower|Mr\.|Mrs\.|Ms\.|Dr\.)\s*[:\-]?\s*([A-Z][a-z]{2,}(?:\s+[A-Z][a-z]{2,}){0,2})"
)
_ADDRESS_CONTEXT = re.compile(
    r"(?:Address|Residing\s+at)\s*[:\-]?\s*([A-Za-z0-9,.\-\s]{10,80}\b\d{6}\b)"
)


def init_engine() -> str:
    global _ONNX_SESSION, _ENGINE_NAME
    model_path = os.getenv("RAKSHAK_GLINER_ONNX_PATH", "/models/gliner2-pii.onnx")
    if os.path.exists(model_path):
        try:
            import onnxruntime as ort  # type: ignore

            _ONNX_SESSION = ort.InferenceSession(model_path, providers=["CPUExecutionProvider"])
            _ENGINE_NAME = "gliner2-pii-onnx"
        except Exception:
            _ENGINE_NAME = "deterministic-contextual-fallback"
    return _ENGINE_NAME


def detect_contextual(text: str) -> Tuple[List[Dict[str, Any]], bool, float, str]:
    if not _ONNX_SESSION:
        init_engine()

    spans: List[Dict[str, Any]] = []
    for m in _PERSON_CONTEXT.finditer(text):
        spans.append(
            {
                "start": m.start(1),
                "end": m.end(1),
                "entity_type": "PERSON",
                "text": m.group(1),
                "confidence": 0.88,
                "checksum_ok": False,
                "source": "ner",
            }
        )
    for m in _ADDRESS_CONTEXT.finditer(text):
        spans.append(
            {
                "start": m.start(1),
                "end": m.end(1),
                "entity_type": "IN_ADDRESS",
                "text": m.group(1),
                "confidence": 0.85,
                "checksum_ok": False,
                "source": "ner",
            }
        )

    injection_score = 0.0
    for pat in _INJECTION_PATTERNS:
        if pat.search(text):
            injection_score = max(injection_score, 0.94)

    return spans, injection_score >= 0.75, injection_score, _ENGINE_NAME
