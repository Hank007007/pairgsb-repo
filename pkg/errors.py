"""Exception types raised while reading a blob.

Every message is built from fixed phrases and structural details of the
stream (offsets, counts).  Payload content is never interpolated into a
message.
"""


class IntakeError(Exception):
    """Base class for every failure raised by the intake layer."""


class OpcodeError(IntakeError):
    """The opcode stream is malformed or contains an unsupported opcode."""

    def __init__(self, reason, offset=None):
        self.reason = reason
        self.offset = offset
        super().__init__(self._render())

    def _render(self):
        if self.offset is None:
            return "malformed pickle stream: %s" % (self.reason,)
        return "malformed pickle stream at offset %d: %s" % (self.offset, self.reason)


class PolicyError(IntakeError):
    """A policy check rejected part of the blob."""

    def __init__(self, reason):
        self.reason = reason
        super().__init__("policy violation: %s" % (reason,))


class RegistryLookupError(PolicyError):
    """A persistent id could not be mapped to a registered object.

    The id itself is kept on the instance for callers that need to act on
    it, but it is not part of the rendered message.
    """

    def __init__(self, pid=None):
        self.pid = pid
        super().__init__("persistent id is not registered")
