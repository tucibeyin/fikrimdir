"""Küçük metin dosyalarını atomik yazar; kontrol noktası dosyası (fkmd -checkpoints) için."""

import os
import tempfile
from pathlib import Path


def write_text_atomic(path: Path, text: str) -> bool:
    """Dosyayı geçici dosya + rename ile değiştirir. İçerik zaten aynıysa dokunmaz; yazdıysa True döner."""
    if path.is_file() and path.read_text() == text:
        return False
    path.parent.mkdir(parents=True, exist_ok=True)
    fd, tmp = tempfile.mkstemp(dir=path.parent, prefix=".tmp-")
    try:
        with os.fdopen(fd, "w") as f:
            f.write(text)
        os.chmod(tmp, 0o644)
        os.replace(tmp, path)
    except BaseException:
        Path(tmp).unlink(missing_ok=True)
        raise
    return True


class FileCheckpointSink:
    def __init__(self, path: str) -> None:
        self._path = Path(path)

    def write(self, text: str) -> bool:
        return write_text_atomic(self._path, text)

    def read(self) -> str:
        return self._path.read_text() if self._path.is_file() else ""
