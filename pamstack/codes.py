"""Return codes, phase names and control vocabulary."""

PAM_SUCCESS = 0
PAM_PERM_DENIED = 6
PAM_AUTH_ERR = 7
PAM_CRED_INSUFFICIENT = 8
PAM_AUTHINFO_UNAVAIL = 9
PAM_USER_UNKNOWN = 10
PAM_MAXTRIES = 11
PAM_NEW_AUTHTOK_REQD = 12
PAM_ACCT_EXPIRED = 13
PAM_SESSION_ERR = 14
PAM_CRED_UNAVAIL = 15
PAM_CRED_EXPIRED = 16
PAM_TRY_AGAIN = 17
PAM_IGNORE = 25
PAM_ABORT = 26

PHASES = ("auth", "account", "password", "session")

KEYWORD_CONTROLS = ("required", "requisite", "sufficient", "optional")

# Action name -> return code. ``default`` names the fallback action for a
# return code that has no explicit entry.
ACTION_CODE = {
    "success": PAM_SUCCESS,
    "new_authtok_reqd": PAM_NEW_AUTHTOK_REQD,
    "perm_denied": PAM_PERM_DENIED,
    "auth_err": PAM_AUTH_ERR,
    "cred_insufficient": PAM_CRED_INSUFFICIENT,
    "authinfo_unavail": PAM_AUTHINFO_UNAVAIL,
    "user_unknown": PAM_USER_UNKNOWN,
    "maxtries": PAM_MAXTRIES,
    "acct_expired": PAM_ACCT_EXPIRED,
    "session_err": PAM_SESSION_ERR,
    "cred_unavail": PAM_CRED_UNAVAIL,
    "cred_expired": PAM_CRED_EXPIRED,
    "try_again": PAM_TRY_AGAIN,
    "ignore": PAM_IGNORE,
    "abort": PAM_ABORT,
}

CODE_ACTION = {code: name for name, code in ACTION_CODE.items()}

ACTION_WORDS = ("ok", "done", "bad", "ignore", "reset")


class ConfigError(Exception):
    """Raised when a stack file or a request cannot be understood."""
