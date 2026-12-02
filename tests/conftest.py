import textwrap


def dumps(source: str) -> bytes:
    return textwrap.dedent(source).strip().encode("utf-8")
