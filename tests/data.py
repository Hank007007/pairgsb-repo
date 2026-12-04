"""Policy tables shared by the test fixtures."""

POLICIES = {
    "deploy-bot": {
        "allowed_subject_issuers": ["https://ci.internal"],
        "allowed_audiences": ["https://build.internal", "https://deploy.internal"],
        "allowed_scopes": ["build:read", "deploy:write", "artifacts:read"],
        "max_ttl": 600,
        "require_actor": True,
    },
    "release-runner": {
        "allowed_subject_issuers": ["https://ci.internal", "https://runner.internal"],
        "allowed_audiences": ["https://deploy.internal"],
        "allowed_scopes": ["deploy:write", "release:publish"],
        "max_ttl": 300,
        "require_actor": False,
    },
    "audit-collector": {
        "allowed_subject_issuers": ["https://idp.internal"],
        "allowed_audiences": ["https://audit.internal"],
        "allowed_scopes": ["audit:read"],
        "max_ttl": 120,
        "require_actor": False,
    },
}
