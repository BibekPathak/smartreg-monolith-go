# Middleware

This contains the code for various middlewares like authentication, logging, exception handling and recovery, caching, timing, etc.

This is generally done by interacting with the request object like looking for specific headers, and reading and writing to a context object that is specific to an individual request. This allows the various parts of API handling to communicate with each other through the context object.

## Example

```mermaid
flowchart TD
    subgraph RequestFlow["HTTP Request Flow"]
        Client["Client Request (Authorization: Bearer <JWT>)"] --> MiddlewareChain
    end

    subgraph MiddlewareChain["Middleware Chain"]
        Logging["Logging Middleware
        - Logs request info
        - ctx passed along"] 
        JWTAuth["JWT Auth Middleware
        - Extracts Token
        - Validates Signature
        - Parses Claims"]
        RoleCheck["Role Checking Middleware
        - Reads claims from context
        - Verifies required role"]

        Logging --> JWTAuth
        JWTAuth -->|Valid Token| ContextAdd["Add user claims to context"]
        JWTAuth -->|Invalid Token| Unauthorized["Return 401 Unauthorized"]
        ContextAdd --> RoleCheck
        RoleCheck -->|Authorized| Handler["Final Handler
        Business Logic
        Uses user from context"]
        RoleCheck -->|Forbidden| Forbidden["Return 403 Forbidden"]
    end

    subgraph ResponseFlow["Response Flow"]
        Handler --> Response["Response to Client"]
        Unauthorized --> Response
        Forbidden --> Response
    end


```