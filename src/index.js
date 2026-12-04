'use strict';

const { createGrants, addShare, addRevocation, setMember, resolveRole } = require('./authz/grants');
const { requiredRoleFor, roleAtLeast } = require('./authz/ops');
const { normalizePath, segments, isUnder } = require('./authz/path');
const { Gateway, createGateway } = require('./gateway/handler');
const { DecisionCache } = require('./gateway/cache');
const { AuditLog } = require('./audit/log');

module.exports = {
  createGrants,
  addShare,
  addRevocation,
  setMember,
  resolveRole,
  requiredRoleFor,
  roleAtLeast,
  normalizePath,
  segments,
  isUnder,
  Gateway,
  createGateway,
  DecisionCache,
  AuditLog,
};
