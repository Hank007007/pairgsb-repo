"""A tiny in-process RESP server used by the test suite."""

import re
import socketserver
import threading


def _bulk(data):
    return b"$" + str(len(data)).encode("ascii") + b"\r\n" + data + b"\r\n"


def _array(items):
    return b"*" + str(len(items)).encode("ascii") + b"\r\n" + b"".join(items)


def _simple(text):
    return b"+" + text.encode("utf-8") + b"\r\n"


def _integer(value):
    return b":" + str(value).encode("ascii") + b"\r\n"


def _error(text):
    return b"-" + text.encode("utf-8") + b"\r\n"


GLOB_CHARS = set("*?[]\\")


def glob_to_regex(pattern):
    out = ["^"]
    i = 0
    while i < len(pattern):
        ch = pattern[i]
        if ch == "\\" and i + 1 < len(pattern):
            out.append(re.escape(pattern[i + 1]))
            i += 2
            continue
        if ch == "*":
            out.append(".*")
        elif ch == "?":
            out.append(".")
        elif ch == "[":
            close = pattern.find("]", i + 1)
            if close == -1:
                out.append(re.escape(ch))
            else:
                body = pattern[i + 1 : close]
                if body.startswith("^"):
                    body = "^" + re.escape(body[1:]).replace("\\-", "-")
                else:
                    body = re.escape(body).replace("\\-", "-")
                out.append("[" + body + "]")
                i = close
        else:
            out.append(re.escape(ch))
        i += 1
    out.append("$")
    return re.compile("".join(out))


class FakeRedis:
    """Just enough of the Redis command set for the exercised code paths."""

    def __init__(self):
        self.data = {}
        self.errors = {}
        self.lock = threading.Lock()
        self.received = []

    def execute(self, args):
        with self.lock:
            self.received.append(args)
            return self._dispatch(args)

    def _dispatch(self, args):
        if not args:
            return _error("ERR empty command")
        name = args[0].upper()

        if name == b"PING":
            return _simple("PONG")
        if name == b"SET":
            if len(args) != 3:
                return _error("ERR wrong number of arguments for 'set'")
            self.data[args[1]] = args[2]
            return _simple("OK")
        if name == b"GET":
            if len(args) != 2:
                return _error("ERR wrong number of arguments for 'get'")
            if args[1] in self.errors:
                return _error(self.errors[args[1]])
            value = self.data.get(args[1])
            return b"$-1\r\n" if value is None else _bulk(value)
        if name == b"MGET":
            cells = []
            for key in args[1:]:
                if key in self.errors:
                    return _error(self.errors[key])
                value = self.data.get(key)
                cells.append(b"$-1\r\n" if value is None else _bulk(value))
            return _array(cells)
        if name == b"DEL":
            removed = 0
            for key in args[1:]:
                if self.data.pop(key, None) is not None:
                    removed += 1
            return _integer(removed)
        if name == b"SCAN":
            return self._scan(args[1:])
        if name == b"EVAL":
            return self._eval(args[1:])
        return _error("ERR unknown command")

    def _scan(self, args):
        pattern = b"*"
        index = 0
        while index < len(args):
            token = args[index].upper()
            if token == b"MATCH" and index + 1 < len(args):
                pattern = args[index + 1]
                index += 2
                continue
            if token == b"COUNT" and index + 1 < len(args):
                index += 2
                continue
            index += 1

        matcher = glob_to_regex(pattern.decode("utf-8", "replace"))
        keys = [
            key
            for key in self.data
            if matcher.match(key.decode("utf-8", "replace"))
        ]
        keys.sort()
        return _array([_bulk(b"0"), _array([_bulk(key) for key in keys])])

    def _eval(self, args):
        if len(args) < 2:
            return _error("ERR wrong number of arguments for 'eval'")
        script = args[0]
        try:
            numkeys = int(args[1])
        except ValueError:
            return _error("ERR value is not an integer or out of range")
        keys = args[2 : 2 + numkeys]
        argv = args[2 + numkeys :]
        if not keys:
            return _error("ERR script accesses a missing key")

        value = self.data.get(keys[0])
        try:
            current = int(value) if value is not None else 0
        except ValueError:
            return _error("ERR value is not an integer or out of range")
        current += 1
        self.data[keys[0]] = str(current).encode("ascii")

        if b"TTL" in script:
            return _array([_integer(current), _integer(-1), _bulk(argv[0] if argv else b"")])
        return _integer(current)


def _read_line(stream):
    line = stream.readline()
    if not line:
        return None
    if not line.endswith(b"\r\n"):
        return None
    return line[:-2]


def _read_request(stream):
    line = _read_line(stream)
    if line is None:
        return None
    if not line:
        return []

    if line[:1] == b"*":
        try:
            count = int(line[1:])
        except ValueError:
            return []
        args = []
        for _ in range(count):
            header = _read_line(stream)
            if header is None or header[:1] != b"$":
                return None
            try:
                length = int(header[1:])
            except ValueError:
                return None
            if length < 0:
                args.append(None)
                continue
            payload = stream.read(length + 2)
            if len(payload) != length + 2 or not payload.endswith(b"\r\n"):
                return None
            args.append(payload[:-2])
        return args

    return line.split(b" ")


class _Handler(socketserver.StreamRequestHandler):
    def handle(self):
        while True:
            args = _read_request(self.rfile)
            if args is None:
                return
            if not args:
                continue
            reply = self.server.store.execute(args)
            try:
                self.wfile.write(reply)
                self.wfile.flush()
            except OSError:
                return


class FakeServer(socketserver.ThreadingTCPServer):
    daemon_threads = True
    allow_reuse_address = True

    def __init__(self):
        super().__init__(("127.0.0.1", 0), _Handler)
        self.store = FakeRedis()


def start_server():
    server = FakeServer()
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    return server
