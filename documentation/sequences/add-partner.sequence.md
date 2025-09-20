## ⛓️ SEQUENCE - Add Partner

### `[POST]` - `/v1.0/partners`

---

### Changelog

| Date     | Description                | Task |
| -------- | -------------------------- | ---- |
| 20250305 | New API : v1.0 Add Partner | -    |

### Impacted Services

- NOPE

### Impacted API

- NOPE

### Response Codes

- `401ZE0101`: unauthorized
- `422ZE0101`: invalid request data
- `422ZE0102`: invalid request header
- `409ZE0101`: data conflict
- `500ZE0102`: failed to create data
- `500ZE0104`: failed to find data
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
    AP->>PD: [POST] /v1.0/partners
    PD->>PS: [POST] /v1.0/partners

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

    PS-->>PS: requestValidation()
    rect rgb(252, 201, 201)
      alt invalid
        PS-->>AP: 422 - 422ZE0101 - invalid request data
        AP-->>O: Failed
      end
    end

    PS-->>PDB: Check unique partner code
    PDB-->>PDB: finding()
    rect rgb(252, 201, 201)
      alt failed
        PDB-->>PS: Failed
        PS-->>AP: 500 - 500ZE0104 - failed when check partner code
        AP-->>O: Failed
      else already_exist
        PDB-->>PS: Partner Code Already Exist
        PS-->>AP: 409 - 409ZE0101 - partner code is already in use
        AP-->>O: Failed
      end
    end

    PS-->>PDB: Check unique email
    PDB-->>PDB: finding()
    rect rgb(252, 201, 201)
      alt failed
        PDB-->>PS: Failed
        PS-->>AP: 500 - 500ZE0104 - failed when check email
        AP-->>O: Failed
      else already_exist
        PDB-->>PS: Email Already Exist
        PS-->>AP: 409 - 409ZE0101 - email is already in use
        AP-->>O: Failed
      end
    end

    PS-->>PDB: Create data

    PDB-->>PDB: process()
    rect rgb(252, 201, 201)
      alt failed_partner
        PDB-->>PS: Failed
        PS-->>AP: 500 - 500ZE0102 - failed to create partner data
        AP-->>O: Failed
      else failed_credential
        PDB-->>PS: Failed
        PS-->>AP: 500 - 500ZE0102 - failed to create partner credential
        AP-->>O: Failed
      end
    end

    PDB-->>PS: Success
    PS-->>PD: 200 - 200ZE0100 - data created successfully
    PD-->>AP: 200 - 200ZE0200 - data created successfully
    AP-->>O: Success
```
