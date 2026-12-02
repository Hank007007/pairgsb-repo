"""Directory model: roles, groups, delegates, and high-risk flags.

The directory is the source of truth for who holds which role and who acts on
another person's behalf. Approvals and grants ask it questions.
"""

from __future__ import annotations

from dataclasses import dataclass, field


@dataclass
class Role:
    name: str
    grants: set[str] = field(default_factory=set)
    members: set[str] = field(default_factory=set)
    high_risk: bool = False

    def add_member(self, member: str) -> None:
        self.members.add(member)

    def remove_member(self, member: str) -> None:
        self.members.discard(member)


@dataclass
class Group:
    name: str
    members: set[str] = field(default_factory=set)

    def add_member(self, member: str) -> None:
        self.members.add(member)

    def remove_member(self, member: str) -> None:
        self.members.discard(member)


class Directory:
    """In-memory role and group directory.

    A group may list another group among its members, and a role may list a
    group among its members. Delegation is recorded as
    ``delegates[principal]`` -> the people who act for that principal.
    """

    def __init__(self) -> None:
        self.roles: dict[str, Role] = {}
        self.groups: dict[str, Group] = {}
        self.people: set[str] = set()
        self.delegates: dict[str, set[str]] = {}

    # -- construction -----------------------------------------------------

    def add_person(self, person: str) -> None:
        self.people.add(person)

    def remove_person(self, person: str) -> None:
        self.people.discard(person)

    def add_role(self, name: str, *, grants=None, high_risk: bool = False) -> Role:
        role = Role(name=name, grants=set(grants or ()), high_risk=high_risk)
        self.roles[name] = role
        return role

    def add_group(self, name: str) -> Group:
        group = Group(name=name)
        self.groups[name] = group
        return group

    def add_delegate(self, principal: str, delegate: str) -> None:
        self.people.add(principal)
        self.people.add(delegate)
        self.delegates.setdefault(principal, set()).add(delegate)

    def add_group_member(self, group: str, member: str) -> None:
        """Add a person or another group as a member of ``group``."""
        if group not in self.groups:
            self.add_group(group)
        self.groups[group].add_member(member)
        if member not in self.groups:
            self.people.add(member)

    def add_role_member(self, role: str, member: str) -> None:
        """Add a person or a group as a member of ``role``."""
        if role not in self.roles:
            self.add_role(role)
        self.roles[role].add_member(member)
        if member not in self.groups:
            self.people.add(member)

    # -- queries ----------------------------------------------------------

    def is_active(self, person: str) -> bool:
        return person in self.people

    def delegates_of(self, principal: str) -> set[str]:
        return set(self.delegates.get(principal, ()))

    def is_delegate_of(self, person: str, principal: str) -> bool:
        return person in self.delegates.get(principal, ())

    def group_members(self, group: str) -> set[str]:
        """Return all people transitively listed on ``group``."""
        return self._group_members(group, set())

    def _group_members(self, group: str, visiting: set[str]) -> set[str]:
        if group not in self.groups or group in visiting:
            return set()
        visiting.add(group)
        people: set[str] = set()
        for member in self.groups[group].members:
            if member in self.groups:
                people |= self._group_members(member, visiting)
            else:
                people.add(member)
        return people

    def role_members(self, role: str) -> set[str]:
        """Return the people who hold ``role``.

        A group among the role's members stands in for all people transitively
        listed on that group.
        """
        if role not in self.roles:
            return set()
        people: set[str] = set()
        for member in self.roles[role].members:
            if member in self.groups:
                people |= self.group_members(member)
            else:
                people.add(member)
        return people

    def holds_role(self, person: str, role: str) -> bool:
        return person in self.role_members(role)

    def role_grants(self, role: str) -> set[str]:
        if role not in self.roles:
            return set()
        return set(self.roles[role].grants)

    def is_high_risk(self, role: str) -> bool:
        return self.roles[role].high_risk
