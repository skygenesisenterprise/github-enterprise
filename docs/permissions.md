# Permissions Documentation

## Overview

Sky Genesis Enterprise GitHub App requires minimal permissions to operate securely and effectively. This document outlines all required permissions and their justification.

## Repository Permissions

### Read Permissions

#### `Contents` - Read access
- **Purpose**: Access repository contents for release validation and deployment authorization
- **Justification**: Required to validate releases and authorize deployments based on repository state
- **Scope**: Read-only access to repository files, branches, and tags

#### `Metadata` - Read access  
- **Purpose**: Access repository metadata for audit logging and validation
- **Justification**: Required to repository information for audit trails and validation contexts
- **Scope**: Read-only access to repository metadata (stars, forks, etc.)

#### `Issues` - Read access
- **Purpose**: Context for release validation and audit correlations
- **Justification**: Optional - provides additional context for release decisions
- **Scope**: Read-only access to issue metadata

#### `Pull requests` - Read access
- **Purpose**: Validate releases against PR state and merge history
- **Justification**: Required for comprehensive release validation
- **Scope**: Read-only access to PR metadata and status

## Organization Permissions

### Read Permissions

#### `Members` - Read access
- **Purpose**: Identify authorized users and teams for deployment decisions
- **Justification**: Required to verify deployment authorization permissions
- **Scope**: Read-only access to organization membership

#### `Administration` - Read access
- **Purpose**: Access organization settings for configuration and compliance
- **Justification**: Required for organization-level governance policies
- **Scope**: Read-only access to organization administration settings

## Webhook Events

### Required Events

#### `Installation`
- **Purpose**: Track when app is installed/uninstalled from repositories or organizations
- **Justification**: Required to maintain installation database and clean up on uninstall

#### `Installation repositories`
- **Purpose**: Track when repositories are added/removed from installations
- **Justification**: Required to maintain accurate repository permissions database

#### `Ping`
- **Purpose**: Health check and connectivity verification
- **Justification**: Required to verify webhook delivery and app responsiveness

### Future Events (V2 Features)

#### `Release`
- **Purpose**: Automatic release validation triggers
- **Justification**: Planned for enhanced release workflow integration

#### `Deployment`
- **Purpose**: Automatic deployment authorization triggers  
- **Justification**: Planned for enhanced deployment workflow integration

## Security Principles

### Least Privilege
- Only request permissions absolutely necessary for core functionality
- All permissions are read-only where possible
- No write permissions required for V1 functionality

### Scope Limitation
- Permissions are limited to repositories where app is explicitly installed
- No organization-wide write access requested
- Granular permission requests rather than broad admin access

### Audit Trail
- All permission usage is logged for compliance
- Access tokens are properly scoped and rotated
- Webhook signatures are verified for security

## Permission Justification Matrix

| Permission | Required For | V1 Function | V2 Future | Risk Level |
|------------|--------------|-------------|------------|------------|
| Contents:Read | Release validation | ✅ | ✅ | Low |
| Metadata:Read | Audit logging | ✅ | ✅ | Low |
| Issues:Read | Context | ⚠️ | ✅ | Low |
| Pull requests:Read | Validation | ⚠️ | ✅ | Low |
| Members:Read | Authorization | ✅ | ✅ | Medium |
| Administration:Read | Configuration | ⚠️ | ✅ | Medium |
| Installation events | Installation tracking | ✅ | ✅ | Low |
| Release events | Triggers | ❌ | ✅ | Low |
| Deployment events | Triggers | ❌ | ✅ | Low |

**Legend**: ✅ = Required, ⚠️ = Optional/Recommended, ❌ = Not Required

## Compliance Notes

### GitHub Marketplace Requirements
- All permissions are disclosed and justified in this documentation
- Privacy policy compliant with GitHub App requirements
- Data handling follows GitHub's terms of service

### Enterprise Considerations
- Permissions respect enterprise governance policies
- No privileged access to organization secrets
- Audit trails support compliance requirements

### Data Protection
- No sensitive repository data is stored permanently
- Webhook payloads are processed and discarded appropriately
- User privacy is maintained throughout processing

## Review and Updates

This permissions document will be reviewed quarterly and updated when:
- New features requiring additional permissions are added
- GitHub permission models change
- Security requirements evolve
- User feedback suggests permission optimization

For questions or concerns about permissions, please contact:
- Security team: security@skygenesisenterprise.com
- Support: support@skygenesisenterprise.com
- GitHub issues: https://github.com/skygenesisenterprise/github-enterprise/issues