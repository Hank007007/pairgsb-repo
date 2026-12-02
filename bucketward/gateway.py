"""Gateway-side request assembly and decision caching."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any

from .arn import arn_account
from .evaluate import Decision, Request, evaluate
from .principal import Caller


@dataclass(frozen=True)
class PolicyStore:
    """Holds the policy documents the gateway evaluates against."""

    bucket_policies: dict = field(default_factory=dict)
    identity_policies: dict = field(default_factory=dict)
    global_denies: Any = None

    def bucket_policy(self, bucket: str) -> Any:
        return self.bucket_policies.get(bucket)

    def identity_policy(self, principal_arn: str) -> Any:
        return self.identity_policies.get(principal_arn)

    def bucket_account(self, bucket: str) -> str | None:
        policy = self.bucket_policy(bucket)
        if isinstance(policy, dict):
            return policy.get("Account")
        return None


def build_caller(
    principal_arn: str | None = None,
    service: str | None = None,
    federated: str | None = None,
) -> Caller:
    """Assemble the caller described by a request."""
    if service:
        return Caller(kind="service", service=service)
    if federated:
        return Caller(kind="federated", arn=federated)
    if principal_arn:
        return Caller(kind="aws", arn=principal_arn, account=arn_account(principal_arn))
    return Caller(kind="anonymous")


@dataclass
class RequestContext:
    """The request context conditions consult."""

    source_ip: str | None = None
    tls: bool | None = None
    session_tags: dict = field(default_factory=dict)
    headers: dict = field(default_factory=dict)

    def as_mapping(self) -> dict:
        return {
            "source_ip": self.source_ip,
            "tls": self.tls,
            "session_tags": dict(self.session_tags),
            "headers": dict(self.headers),
        }


@dataclass
class Gateway:
    """Authorizes S3-style requests against a policy store."""

    store: PolicyStore
    _cache: dict = field(default_factory=dict)

    def cache_key(self, request: Request, version: str) -> tuple:
        context = request.context
        if isinstance(context, dict):
            context_key = tuple(
                sorted((key, _freeze(value)) for key, value in context.items())
            )
        else:
            context_key = context
        return (
            version,
            request.caller.kind,
            request.caller.arn,
            request.caller.service,
            request.caller.account,
            request.action,
            request.resource,
            request.bucket_account,
            context_key,
        )

    def invalidate(self) -> None:
        self._cache.clear()

    def authorize(
        self,
        action: str,
        resource: str,
        principal_arn: str | None = None,
        service: str | None = None,
        federated: str | None = None,
        context: RequestContext | None = None,
        version: str = "1",
        bucket: str | None = None,
    ) -> Decision:
        caller = build_caller(
            principal_arn=principal_arn, service=service, federated=federated
        )
        ctx = context or RequestContext()
        request = Request(
            caller=caller,
            action=action,
            resource=resource,
            context=ctx.as_mapping(),
            bucket_account=self.store.bucket_account(bucket or ""),
        )
        key = self.cache_key(request, version)
        if key in self._cache:
            return self._cache[key]
        target_bucket = bucket or _bucket_from_resource(resource)
        decision = evaluate(
            self.store.bucket_policy(target_bucket),
            self.store.identity_policy(caller.identity or ""),
            self.store.global_denies,
            request,
        )
        self._cache[key] = decision
        return decision


def _bucket_from_resource(resource: str) -> str:
    try:
        from .arn import parse_arn

        return parse_arn(resource).resource.split("/", 1)[0]
    except (TypeError, ValueError):
        return ""


def _freeze(value: Any):
    if isinstance(value, dict):
        return tuple(sorted((key, _freeze(item)) for key, item in value.items()))
    if isinstance(value, (list, tuple)):
        return tuple(_freeze(item) for item in value)
    return value
