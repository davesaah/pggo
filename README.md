# pggo

pggo is a PostgreSQL stored-routine Go client generator. It generates type-safe Go code from PostgreSQL functions (WIP) and stored procedures (planned) ready for use.

## What pggo is not

- It is not an ORM.
- It is not a query builder.
- It does not define sql schema. 

## Overview

pggo generates Go bindings for PostgreSQL functions and procedures. PostgreSQL is the only source of truth.

Users only:

1. List routines in a `pggo.yaml` file.
2. Set database connection via environment variables.
3. Run the generator.

## Usage

### 1. Define routines in `pggo.yaml`

```yaml
functions:
  - get_user
  - list_users
  - create_user
  
procedures:
  - transer_funds
```

### 2. Set Environment Variables

```bash
export PG_HOST=localhost
export PG_PORT="5432"
export PG_DATABASE=mydb
export PG_USER=user
export PG_PASSWORD=pass
export PG_SCHEMA="fatch"
```

### 3. Generate Go Bindings

```bash
pggo generate
```
