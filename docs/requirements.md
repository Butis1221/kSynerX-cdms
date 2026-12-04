# Requirements Analysis

## 1. Problem Statement

CDMS is a system used to detect and store product data changes. Product data can come through three channels: polling Vietful, receiving webhook callbacks, and uploading Excel. The system must not store old data or duplicate data. When a system crashes and recovers, CDMS must ensure that no data is lost and no data is stored twice. If multiple channels send requests at the same time, the system must ensure each change is stored only once.

## 2. Components

| Component | Responsibility | Talks to |
|-----------|----------------|----------|
| Emulating Vietful Service (EVS) | Emulates product data and creates product via seed with faker. Every 3 minutes a cron job will run, it will update product and create product. Two main objectives are to serve create, update, get API and send webhook through outbox | CDMS can send request. EVS can send data to CDMS  |
| Vietful DB | Stores product data and the outbox. Outbox store data that has not been sent through webhook yet  | It serve for EVS so that only EVS can read and write |
| CDMS | Receiving product data through three channels and only store new data. Don't store old data and duplicate data | Polling data from EVS, receiving webhook callbacks, and uploading Excel |
| Change Database | Keeping version history | CDMS can read and write |
| REST Client | Script upload file Excel | CDMS |

###  Component Diagram
```mermaid
flowchart LR
    subgraph G1["Emulating Vietful Service (EVS)"]
        EVS[EVS] --> ADB[(Vietful Database)]
    end

    subgraph G2["Change Data Management Service (CDMS)"]
        CDMS[CDMS] --> BDB[(Change Database)]
    end

    RC[REST Client]

    CDMS -->|HTTP GET /api/v1/Products| EVS
    EVS -->|HTTP POST /api/v1/webhooks/vietful| CDMS
    RC -->|HTTP POST /api/v1/product-imports| CDMS
```

### Design Boundaries
- **Black box:** Each side conversation through HTTP, and CDMS never read EVS DB. If the system swap EVS for real Vietful, there is no anything to change CDMS
- **Separate databases:** Two databases, one for each service. It related about testcase failure testing.
- **Webhook sender:** EVS is also EmulatingCallbackClient, webhook data are the same polling, and ooutbox
prevent missing webhook

## 3. Product Data
### 3.1 Endpoint Overview

| Endpoint | Method | Purpose | Identifier used |
|----------|--------|---------|-----------------|
| /api/v1/Products| GET | Get product list | Optional filter |
| /api/v1/Products | POST | Create Products | Optional filter |
| /api/v1/Products/{partnerSKU} | GET | Get a product by partnerSKU | partnerSKU (path) |
| /api/v1/Products/{id} | PUT | Update a product | id = productId (path) |
| /api/v1/Products/{id}/activate | PUT | Activate a product to activate| productId (path)|
| /api/v1/Products/{id}/de-activate | PUT | De-activate a product to | productId (path)|
| /api/v1/Products/{id}/update-partner-sku | PUT | Update partner sku | productId (path) |
| /api/v1/Products/{id}/swap-partner-sku | PUT | Swap partner sku | productId (path) |

### 3.2 Product Data Model

Fields returned by `GET /api/v1/Products` (`ProductDto`):

| Field | Type | Nullable | Notes |
|-------|------|----------|-------|
| productId | integer (int32) | no | |
| sku | string | yes | |
| partnerSKU | string | yes | |
| productName | string | yes | |
| assetType | string | yes | |
| hasSerial | boolean | no | |
| hasExpiration | boolean | no | |
| color | string | yes | |
| size | string | yes | |
| description | string | yes | |
| isActive | boolean | no | |
| units | array of string | — | |
| categories | array of `{ categoryCode, categoryName }` | — | |

Details (`GET /api/v1/Products/{partnerSKU}`, `ProductFullDetailDto`): Details also includes units (object), productBundles, IsExpiryDate etc..

Source: https://ext.stg.vnfai.com/doc/index.html#tag/Products

### 3.3 Observation & Constraints

| # | Observation | Evidence | Impact on CDMS |
|---|-------------|----------|----------------|
| #01 | The Product API return no field updated_at or version | Schema ProductDto, ProductFullDetailDto | How to CDMS know that product has changed? |
| 02 | The Product API return no field total count | Response GET /Products | When polling know that it need to stop? |
| 03 |
