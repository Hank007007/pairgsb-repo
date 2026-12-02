"""End-to-end intake pipeline.

Wire a payload through the stages described in ``docs/normalize.md`` §4.1 and
return the persistence record. The pipeline is the only supported entry point
for callers that want a record rather than an intermediate value.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional, Tuple

from .normalize import Normalizer
from .parser import parse_json
from .schema import TenantSchema, validate
from .store import Record, Store


@dataclass
class IntakeResult:
    """The outcome of one intake call."""

    tenant: str
    document: Dict[str, Any]
    record: Record
    strict: bool


class Intake:
    """Processes payloads for one tenant at a time."""

    def __init__(
        self,
        schema: Optional[TenantSchema] = None,
        store: Optional[Store] = None,
    ) -> None:
        self.schema = schema
        self.store = store if store is not None else Store()
        self.normalizer = Normalizer()

    @property
    def strict(self) -> bool:
        return self.schema is not None

    def _tenant(self) -> str:
        if self.schema is not None:
            return self.schema.tenant
        return "lenient"

    def process(self, payload: bytes) -> Record:
        pairs: List[Tuple[str, Any]] = parse_json(payload)
        document = self.normalizer.normalize(pairs, strict=self.strict)
        if self.schema is not None:
            validate(document, self.schema)
        return self.store.put(self._tenant(), document)

    def submit(self, payload: bytes) -> IntakeResult:
        record = self.process(payload)
        return IntakeResult(
            tenant=record.tenant,
            document=record.document,
            record=record,
            strict=self.strict,
        )
