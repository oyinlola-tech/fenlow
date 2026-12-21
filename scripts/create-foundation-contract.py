"""Maintain the initial OpenAPI contract. Extend this file when adding endpoints."""
import json
from pathlib import Path

def obj(properties, required=None):
    return {"type": "object", "properties": properties, "required": required or list(properties)}

def ref(name):
    return {"$ref": f"#/components/schemas/{name}"}

string = {"type": "string"}
uuid = {"type": "string", "format": "uuid"}
timestamp = {"type": "string", "format": "date-time"}
schemas = {
    "RegisterRequest": obj({"email": string, "name": string, "password": string}),
    "LoginRequest": obj({"email": string, "password": string}),
    "TokenRequest": obj({"token": string}),
    "WorkspaceRequest": obj({"name": string}),
    "InviteRequest": obj({"email": string, "role": string}),
    "RoleRequest": obj({"role": string}),
    "Workspace": obj({"id": uuid, "name": string, "role": string, "trialEndsAt": timestamp, "createdAt": timestamp}),
    "Member": obj({"id": uuid, "name": string, "email": string, "role": string}),
    "Error": obj({"error": string}),
    "LoginResponse": obj({"token": string}),
    "RegistrationResponse": obj({"status": string}),
}
paths = {}
def route(path, method, operation, status, request=None, response=None, secured=False, params=()):
    result = {"operationId": operation, "responses": {str(status): {"description": "Success"},
        "400": {"description": "Invalid request", "content": {"application/json": {"schema": ref("Error")}}},
        "401": {"description": "Authentication required"}, "403": {"description": "Access denied"},
        "409": {"description": "Conflict or limit reached"}, "500": {"description": "Internal error"}}}
    if response:
        result["responses"][str(status)]["content"] = {"application/json": {"schema": response}}
    if request:
        result["requestBody"] = {"required": True, "content": {"application/json": {"schema": ref(request)}}}
    if secured:
        result["security"] = [{"session": []}, {"bearer": []}]
    if params:
        result["parameters"] = [{"name": p, "in": "path", "required": True, "schema": uuid} for p in params]
    paths.setdefault(path, {})[method] = result

route("/v1/auth/register", "post", "register", 202, "RegisterRequest", ref("RegistrationResponse"))
route("/v1/auth/verify", "post", "verifyEmail", 204, "TokenRequest")
route("/v1/auth/login", "post", "login", 204, "LoginRequest")
paths["/v1/auth/login"]["post"]["responses"]["200"] = {"description": "Mobile session token", "content": {"application/json": {"schema": ref("LoginResponse")}}}
paths["/v1/auth/login"]["post"]["parameters"] = [{"name": "X-Fenlow-Client", "in": "header", "schema": string}]
route("/v1/auth/logout", "post", "logout", 204, secured=True)
route("/v1/workspaces", "get", "listWorkspaces", 200, response={"type": "array", "items": ref("Workspace")}, secured=True)
route("/v1/workspaces", "post", "createWorkspace", 201, "WorkspaceRequest", ref("Workspace"), True)
route("/v1/workspaces/{id}/invitations", "post", "inviteMember", 202, "InviteRequest", secured=True, params=("id",))
route("/v1/invitations/accept", "post", "acceptInvitation", 204, "TokenRequest", secured=True)
route("/v1/workspaces/{id}/members", "get", "listMembers", 200, response={"type": "array", "items": ref("Member")}, secured=True, params=("id",))
route("/v1/workspaces/{id}/members/{member}", "post", "updateMember", 204, "RoleRequest", secured=True, params=("id", "member"))
route("/v1/workspaces/{id}/members/{member}", "delete", "removeMember", 204, secured=True, params=("id", "member"))
spec = {"openapi": "3.0.3", "info": {"title": "Fenlow API", "version": "0.1.0"},
    "servers": [{"url": "http://localhost:8080"}], "paths": paths,
    "components": {"schemas": schemas, "securitySchemes": {
        "session": {"type": "apiKey", "in": "cookie", "name": "fenlow_session"},
        "bearer": {"type": "http", "scheme": "bearer"}}}}
Path("packages/api-contracts/openapi.json").write_text(json.dumps(spec, indent=2) + "\n")
