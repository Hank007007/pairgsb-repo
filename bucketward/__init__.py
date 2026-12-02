"""bucketward — authorization evaluator for the internal object-storage gateway."""

from .arn import Arn, arn_account, match_action, match_resource, parse_arn
from .conditions import eval_condition
from .evaluate import Decision, Request, evaluate, evaluate_policy
from .gateway import Gateway, PolicyStore, RequestContext, build_caller
from .policy import (
    Element,
    FlatStatement,
    Statement,
    flatten_statements,
    load_policy,
    raw_statements,
)
from .principal import Caller, match_not_principal, match_principal

__all__ = [
    "Arn",
    "Caller",
    "Decision",
    "Element",
    "FlatStatement",
    "Gateway",
    "PolicyStore",
    "Request",
    "RequestContext",
    "Statement",
    "arn_account",
    "build_caller",
    "eval_condition",
    "evaluate",
    "evaluate_policy",
    "flatten_statements",
    "load_policy",
    "match_action",
    "match_not_principal",
    "match_principal",
    "match_resource",
    "parse_arn",
    "raw_statements",
]
