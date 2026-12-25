# Архитектура и компоненты системы

Система построена по трёхзвенной клиент-серверной архитектуре с централизованным шлюзом RBAC.

```mermaid
flowchart TB
    FE["Frontend SPA (React + TypeScript)"] -->|"HTTPS / JSON + JWT"| GW["API Router & RBAC (Go + Gin)"]
    GW --> P["Points & Grades"]
    GW --> S["Schedule & Quidditch"]
    GW --> D["Dorm & Discipline"]
    P & S & D -->|"SQL / ACID"| DB[("PostgreSQL")]
```