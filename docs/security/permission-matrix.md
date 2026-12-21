# Staff permission matrix

The registry is seeded in migration 002. Super Admins receive all registered permissions. Every other role receives only explicitly assigned permissions. Roles classify staff accounts and do not grant implicit access.

| Permission | Implemented capability |
| --- | --- |
| users.read | Search user names and emails |
| workspaces.read | Search workspace names and IDs |
| support.access_customer_view | Start and inspect a restricted workspace metadata session |
| support.read | Read internal notes during authorized support access |
| support.respond | Add internal notes during authorized support access |
| operations.read | View registered user and workspace counts, Redis connectivity and River job counts |
| admins.read | View staff directory and permission registry |
| admins.manage | Super Admins can invite, revoke and assign permissions |
| super_admins.create | Super Admins can invite another Super Admin |
| super_admins.manage | Super Admins can revoke another Super Admin |
| audit.read | Read recent staff audit events |

Other registry permissions reserve names for future capabilities. They currently authorize no additional endpoints. Changing permissions requires fresh MFA, a reason and explicit confirmation. Operators cannot modify their own assignments.
