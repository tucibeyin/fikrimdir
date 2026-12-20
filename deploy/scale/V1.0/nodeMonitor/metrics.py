"""Prometheus metin biçimi (exposition format 0.0.4): küçük, bağımlılıksız kayıt defteri ve /metrics HTTP ucu.

Yalnız standart kütüphane. Kayıt defteri iş mantığını bilmez; ajan değerleri set/inc ile yazar, Prometheus okur.
"""
import http.server
import threading


def _labels(labels):
    if not labels:
        return ""
    esc = lambda v: str(v).replace("\\", "\\\\").replace('"', '\\"').replace("\n", "\\n")
    return "{" + ",".join(f'{k}="{esc(v)}"' for k, v in sorted(labels.items())) + "}"


class Metrics:
    """İş parçacığı güvenli gauge ve counter kaydı."""

    def __init__(self):
        self._lock = threading.Lock()
        self._meta = {}    # ad -> (tür, açıklama), tanım sırasıyla
        self._values = {}  # (ad, etiket-çifti) -> değer

    def describe(self, name, kind, help_text):
        with self._lock:
            self._meta[name] = (kind, help_text)

    def set(self, name, value, **labels):
        with self._lock:
            self._values[(name, tuple(sorted(labels.items())))] = float(value)

    def inc(self, name, amount=1, **labels):
        key = (name, tuple(sorted(labels.items())))
        with self._lock:
            self._values[key] = self._values.get(key, 0.0) + amount

    def render(self):
        with self._lock:
            out = []
            for name, (kind, help_text) in self._meta.items():
                out.append(f"# HELP {name} {help_text}")
                out.append(f"# TYPE {name} {kind}")
                for (n, lab), v in sorted(self._values.items()):
                    if n == name:
                        out.append(f"{name}{_labels(dict(lab))} {v!r}")
            return "\n".join(out) + "\n"


def serve(metrics, host, port):
    """/metrics ucunu arka plan iş parçacığında yayınlar; sunucuyu döndürür (testte kapatmak için)."""

    class Handler(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            if self.path != "/metrics":
                self.send_error(404)
                return
            body = metrics.render().encode()
            self.send_response(200)
            self.send_header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, *args):  # sessiz
            pass

    srv = http.server.ThreadingHTTPServer((host, port), Handler)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv
