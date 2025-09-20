## ⛓️ SEQUENCE - Update Partner

### `[PATCH]` - `/v1.0/partners/:id`

---

### Changelog
| Date | Description | Task |
| --- | --- | --- |
| 20250305 | New API : v1.0 Update Partner | - |

### Impacted Services
- NOPE

### Impacted API
- NOPE

### Response Codes
- `401ZE0101`: unauthorized
- `422ZE0101`: invalid request data
- `422ZE0102`: invalid request header
- `422ZE0103`: invalid param usage
- `409ZE0101`: data conflict
- `500ZE0101`: general error
- `500ZE0103`: failed to update data
- `200ZE0100`: successfull
- `200ZE0200`: successfull

### Flow
```mermaid
sequenceDiagram
    actor O as Ops
    participant AP as Admin Portal
    participant PD as Admin Portal Adapter
    participant PS as Partner Service
    participant PDB as Partner DB

    autonumber

    O->>AP: Add Partner
    AP->>PD: [PATCH] /v1.0/partners/:id
    PD->>PS: [PATCH] /v1.0/partners/:id

    PS-->>PS: apiKeyValidation()
    rect rgb(252, 201, 201)
      alt invalid
        PS-->>AP: 401 - 401ZE0101 - you do not have permission to access this API
        AP-->>O: Failed
      end
    end

    PS-->>PS: headerValidation()
    rect rgb(252, 201, 201)
      alt invalid
        PS-->>AP: 422 - 422ZE0102 - invalid trace id
        AP-->>O: Failed
      end
    end

    PS-->>PS: parameterValidation()
    rect rgb(252, 201, 201)
      alt invalid
        PS-->>AP: 422 - 422ZE0103 - invalid partner id
        AP-->>O: Failed
      end
    end

    PS-->>PS: requestValidation()
    rect rgb(252, 201, 201)
      alt invalid
        PS-->>AP: 422 - 422ZE0101 - invalid request data
        AP-->>O: Failed
      end
    end

    PS-->>PDB: Check unique email
    PDB-->>PDB: finding()
    rect rgb(252, 201, 201)
      alt failed
        PDB-->>PS: Failed
        PS-->>AP: 500 - 500ZE0104 - failed to find data
        AP-->>O: Failed
      else already_exist
        PDB-->>PS: Email Already Exist
        PS-->>AP: 409 - 409ZE0102 - email is already in use
        AP-->>O: Failed
      end
    end

    PS-->>PDB: Update data

    PDB-->>PDB: process()
    rect rgb(252, 201, 201)
      alt failed
        PDB-->>PS: Failed
        PS-->>AP: 500 - 500ZE0103 - failed to update partner
        AP-->>O: Failed
      end
    end

    PDB-->>PS: Success
    PS-->>PD: 200 - 200ZE0100 - data updated successfully
    PD-->>AP: 200 - 200ZE0200 - data updated successfully
    AP-->>O: Success
```