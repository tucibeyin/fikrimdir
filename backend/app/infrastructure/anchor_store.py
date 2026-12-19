"""Çıpaları dosya sistemine yazar: <yükseklik>.ots (kanıt) ve <yükseklik>.json (meta). Yazma atomiktir."""

import os
import tempfile
from pathlib import Path

from app.domain.models import Anchor


class FileAnchorStore:
    def __init__(self, directory: str) -> None:
        self._dir = Path(directory)

    def _write(self, path: Path, data: bytes) -> None:
        self._dir.mkdir(parents=True, exist_ok=True)
        fd, tmp = tempfile.mkstemp(dir=self._dir, prefix=".tmp-")
        try:
            with os.fdopen(fd, "wb") as f:
                f.write(data)
            os.replace(tmp, path)
        except BaseException:
            Path(tmp).unlink(missing_ok=True)
            raise

    def save(self, anchor: Anchor, proof: bytes) -> None:
        self._write(self._dir / f"{anchor.height}.ots", proof)
        # Meta en son yazılır: meta görünüyorsa kanıt da tamdır.
        self._write(self._dir / f"{anchor.height}.json", anchor.model_dump_json().encode())

    def get(self, height: int) -> Anchor | None:
        path = self._dir / f"{height}.json"
        return Anchor.model_validate_json(path.read_bytes()) if path.is_file() else None

    def proof(self, height: int) -> bytes | None:
        path = self._dir / f"{height}.ots"
        return path.read_bytes() if path.is_file() else None

    def list(self) -> list[Anchor]:
        if not self._dir.is_dir():
            return []
        return [Anchor.model_validate_json(p.read_bytes()) for p in self._dir.glob("*.json")]
